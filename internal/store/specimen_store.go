package store

import (
	"database/sql"
	"time"

	"task172-planktonid/internal/model"
)

// CreateSpecimen 插入样本并返回含默认值的完整实体。
func (s *Store) CreateSpecimen(in model.CreateSpecimenInput, keyVersion int) (*model.Specimen, error) {
	sp := &model.Specimen{
		ID:          "spc-" + randSuffix(),
		Researcher:  in.Researcher,
		Station:     in.Station,
		CollectedAt: in.CollectedAt,
		DepthM:      in.DepthM,
		SampleDesc:  in.SampleDesc,
		Status:      model.SpecPendingObservation,
		KeyVersion:  keyVersion,
		Rev:         1,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	_, err := s.db.Exec(
		`INSERT INTO specimens(id, researcher, station, collected_at, depth_m, sample_desc, status, key_version, rev, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		sp.ID, sp.Researcher, sp.Station, fmtTime(sp.CollectedAt), sp.DepthM, sp.SampleDesc, sp.Status, sp.KeyVersion, sp.Rev, fmtTime(sp.CreatedAt), fmtTime(sp.UpdatedAt),
	)
	if err != nil {
		return nil, err
	}
	for _, h := range in.Images {
		if _, err := s.AddImage(sp.ID, h, "", 0, in.Researcher); err != nil {
			return nil, err
		}
	}
	sp.ImageHashes, _ = s.ImageHashes(sp.ID)
	return sp, nil
}

// GetSpecimen 按 ID 取样本（含图像哈希）。
func (s *Store) GetSpecimen(id string) (*model.Specimen, error) {
	row := s.db.QueryRow(
		`SELECT id, researcher, station, collected_at, depth_m, sample_desc, status, key_version, rev, created_at, updated_at
		 FROM specimens WHERE id=?`, id)
	sp, err := scanSpecimen(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	sp.ImageHashes, _ = s.ImageHashes(id)
	return sp, nil
}

// ListSpecimens 分页列出样本，可按状态过滤。
func (s *Store) ListSpecimens(status string, page model.Page) ([]*model.Specimen, int, error) {
	page = page.Normalize()
	where := ""
	args := []any{}
	if status != "" {
		where = " WHERE status=?"
		args = append(args, status)
	}
	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM specimens"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := "SELECT id, researcher, station, collected_at, depth_m, sample_desc, status, key_version, rev, created_at, updated_at FROM specimens" +
		where + " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, page.Limit, page.Offset)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, 0, err
	}
	var out []*model.Specimen
	for rows.Next() {
		sp, err := scanSpecimen(rows)
		if err != nil {
			rows.Close()
			return nil, 0, err
		}
		out = append(out, sp)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, 0, err
	}
	rows.Close() // 关闭结果集后再加载图像哈希，避免嵌套查询死锁
	for _, sp := range out {
		sp.ImageHashes, _ = s.ImageHashes(sp.ID)
	}
	return out, total, nil
}

// UpdateSpecimen 更新可编辑字段并递增版本号（乐观并发）。
func (s *Store) UpdateSpecimen(id string, in model.UpdateSpecimenInput) (*model.Specimen, error) {
	sp, err := s.GetSpecimen(id)
	if err != nil {
		return nil, err
	}
	if sp.Sealed() {
		return nil, model.ErrSealed
	}
	sp.Station = in.Station
	sp.SampleDesc = in.SampleDesc
	sp.Rev++
	sp.UpdatedAt = time.Now().UTC()
	res, err := s.db.Exec(
		`UPDATE specimens SET station=?, sample_desc=?, rev=?, updated_at=? WHERE id=?`,
		sp.Station, sp.SampleDesc, sp.Rev, fmtTime(sp.UpdatedAt), id,
	)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, model.ErrNotFound
	}
	return sp, nil
}

// BindSpecimenKeyVersion 把样本绑定到新的分类键版本并启动新一轮鉴定。
// version 即样本要绑定到的目标键版本，必须严格大于当前绑定的版本：
// 新键轮次只能绑定更新的版本，禁止回退到旧版本（历史结论快照已冻结
// 原版本，回退会让新一轮推断错按旧键，破坏"分类键更新只产生新复核轮次"
// 的业务不变量）。键版本与观察状态一起落盘，使重启无法意外地按上一
// 版本恢复推断。
func (s *Store) BindSpecimenKeyVersion(id string, version int, by string) (*model.Specimen, error) {
	if version <= 0 {
		return nil, model.ErrInvalidState
	}
	sp, err := s.GetSpecimen(id)
	if err != nil {
		return nil, err
	}
	if sp.Sealed() {
		return nil, model.ErrSealed
	}
	if version <= sp.KeyVersion {
		return nil, model.ErrInvalidState
	}
	from := sp.Status
	sp.KeyVersion = version
	if sp.Status != model.SpecPendingObservation {
		sp.Status = model.SpecPendingObservation
	}
	sp.Rev++
	sp.UpdatedAt = time.Now().UTC()
	if _, err := s.db.Exec(
		`UPDATE specimens SET key_version=?, status=?, rev=?, updated_at=? WHERE id=?`,
		sp.KeyVersion, sp.Status, sp.Rev, fmtTime(sp.UpdatedAt), id,
	); err != nil {
		return nil, err
	}
	s.AppendAudit("specimen", id, from, sp.Status, by, "bind classification key version")
	return sp, nil
}

// SetSpecimenStatus 状态机流转：先校验合法性，再更新并记录审计。
func (s *Store) SetSpecimenStatus(id, to, by, note string) (*model.Specimen, error) {
	sp, err := s.GetSpecimen(id)
	if err != nil {
		return nil, err
	}
	if !sp.CanTransition(to) {
		return nil, model.ErrInvalidState
	}
	from := sp.Status
	sp.Status = to
	sp.Rev++
	sp.UpdatedAt = time.Now().UTC()
	if _, err := s.db.Exec(
		`UPDATE specimens SET status=?, rev=?, updated_at=? WHERE id=?`,
		to, sp.Rev, fmtTime(sp.UpdatedAt), id,
	); err != nil {
		return nil, err
	}
	s.AppendAudit("specimen", id, from, to, by, note)
	return sp, nil
}

// scanSpecimen 从行扫描样本字段。
func scanSpecimen(scanner interface {
	Scan(dest ...any) error
}) (*model.Specimen, error) {
	var sp model.Specimen
	var ca, ct, ut string
	if err := scanner.Scan(&sp.ID, &sp.Researcher, &sp.Station, &ca, &sp.DepthM, &sp.SampleDesc, &sp.Status, &sp.KeyVersion, &sp.Rev, &ct, &ut); err != nil {
		return nil, err
	}
	sp.CollectedAt = parseTime(ca)
	sp.CreatedAt = parseTime(ct)
	sp.UpdatedAt = parseTime(ut)
	return &sp, nil
}

// randSuffix 生成 10 位随机后缀用于实体 ID。
func randSuffix() string {
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, 10)
	n := time.Now().UnixNano()
	for i := range b {
		n = n*6364136223846793005 + 1442695040888963407
		b[i] = chars[uint64(n>>33)%uint64(len(chars))]
	}
	return string(b)
}

func fmtTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}
