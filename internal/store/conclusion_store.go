package store

import (
	"database/sql"
	"time"

	"task172-planktonid/internal/model"
)

// CreateConclusion 创建结论草案。
func (s *Store) CreateConclusion(specimenID, taxon string, keyVersion int) (*model.Conclusion, error) {
	c := &model.Conclusion{
		ID:         "cln-" + randSuffix(),
		SpecimenID: specimenID,
		Taxon:      taxon,
		KeyVersion: keyVersion,
		Status:     model.ConcDraft,
		CreatedAt:  time.Now().UTC(),
	}
	_, err := s.db.Exec(
		`INSERT INTO conclusions(id, specimen_id, taxon, key_version, status, snapshot_json, created_at, published_at)
		 VALUES(?,?,?,?,?,'{}',?,NULL)`,
		c.ID, c.SpecimenID, c.Taxon, c.KeyVersion, c.Status, fmtTime(c.CreatedAt),
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetConclusion 取结论。
func (s *Store) GetConclusion(id string) (*model.Conclusion, error) {
	row := s.db.QueryRow(
		`SELECT id, specimen_id, taxon, key_version, status, snapshot_json, created_at, published_at FROM conclusions WHERE id=?`, id)
	c, err := scanConclusion(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ConclusionsForSpecimen 列出样本的全部结论（含历史替代轮次）。
func (s *Store) ConclusionsForSpecimen(specimenID string) ([]*model.Conclusion, error) {
	rows, err := s.db.Query(
		`SELECT id, specimen_id, taxon, key_version, status, snapshot_json, created_at, published_at
		 FROM conclusions WHERE specimen_id=? ORDER BY created_at DESC`, specimenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.Conclusion
	for rows.Next() {
		c, err := scanConclusion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// LatestPublishedConclusion 返回样本最新已发布结论（无则 nil）。
func (s *Store) LatestPublishedConclusion(specimenID string) (*model.Conclusion, error) {
	row := s.db.QueryRow(
		`SELECT id, specimen_id, taxon, key_version, status, snapshot_json, created_at, published_at
		 FROM conclusions WHERE specimen_id=? AND status=? ORDER BY created_at DESC LIMIT 1`,
		specimenID, model.ConcPublished)
	c, err := scanConclusion(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// SetConclusionStatus 结论状态机流转（含审计）。published 时记录发布时间。
func (s *Store) SetConclusionStatus(id, to, by string) (*model.Conclusion, error) {
	c, err := s.GetConclusion(id)
	if err != nil {
		return nil, err
	}
	allowed := map[string][]string{
		model.ConcDraft:     {model.ConcReviewed, model.ConcSuperseded},
		model.ConcReviewed:  {model.ConcPublished, model.ConcSuperseded},
		model.ConcPublished: {model.ConcSuperseded},
	}
	ok := false
	for _, n := range allowed[c.Status] {
		if n == to {
			ok = true
			break
		}
	}
	if !ok {
		return nil, model.ErrInvalidState
	}
	from := c.Status
	c.Status = to
	var pub *string
	if to == model.ConcPublished {
		p := fmtTime(time.Now().UTC())
		pub = &p
		t := parseTime(p)
		c.PublishedAt = &t
	}
	_, err = s.db.Exec(
		`UPDATE conclusions SET status=?, published_at=? WHERE id=?`, to, pub, id,
	)
	if err != nil {
		return nil, err
	}
	s.AppendAudit("conclusion", id, from, to, by, "")
	return c, nil
}

// UpdateConclusionSnapshot 冻结证据快照（按结论主键定位行）。
// id 是结论 ID，而非样本 ID：快照必须落到所属结论行，
// 否则发布后的结论读回空快照，违反"发布即冻结证据"不变量。
func (s *Store) UpdateConclusionSnapshot(id string, snap model.Snapshot) error {
	sJSON, err := marshal(snap)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(`UPDATE conclusions SET snapshot_json=? WHERE id=?`, sJSON, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// scanConclusion 从行扫描结论。
func scanConclusion(scanner interface {
	Scan(dest ...any) error
}) (*model.Conclusion, error) {
	var c model.Conclusion
	var sJSON, ct, pa sql.NullString
	if err := scanner.Scan(&c.ID, &c.SpecimenID, &c.Taxon, &c.KeyVersion, &c.Status, &sJSON, &ct, &pa); err != nil {
		return nil, err
	}
	c.CreatedAt = parseTime(ct.String)
	if pa.Valid {
		t := parseTime(pa.String)
		c.PublishedAt = &t
	}
	if sJSON.Valid {
		_ = unmarshal(sJSON.String, &c.Snapshot)
	}
	return &c, nil
}

// PublishedConclusionCount 返回已发布结论数。
func (s *Store) PublishedConclusionCount() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM conclusions WHERE status=?`, model.ConcPublished).Scan(&n)
	return n, err
}
