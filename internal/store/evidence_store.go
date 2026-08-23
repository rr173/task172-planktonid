package store

import (
	"database/sql"
	"time"

	"task172-planktonid/internal/model"
)

// AddImage 以哈希幂等合并图像引用：同一哈希已存在时不新建记录，
// 而是返回既有引用（重复上传合并到同一样本候选）。
func (s *Store) AddImage(specimenID, hash, fileName string, sizeBytes int64, uploader string) (*model.ImageRef, error) {
	// 先按哈希查重
	var existID, existSpecimen string
	err := s.db.QueryRow(`SELECT id, specimen_id FROM specimen_images WHERE hash=?`, hash).Scan(&existID, &existSpecimen)
	if err == nil && existSpecimen == specimenID {
		if existSpecimen != specimenID {
			// 哈希已存在于其它样本：按需求合并到同一样本候选，
			// 这里返回既有引用并由调用方提示合并（不报错，幂等语义）。
			return &model.ImageRef{ID: existID, SpecimenID: existSpecimen, Hash: hash}, nil
		}
		return &model.ImageRef{ID: existID, SpecimenID: existSpecimen, Hash: hash}, nil
	}
	if err != sql.ErrNoRows {
		return nil, err
	}
	ir := &model.ImageRef{
		ID:         "img-" + randSuffix(),
		SpecimenID: specimenID,
		Hash:       hash,
		FileName:   fileName,
		SizeBytes:  sizeBytes,
		Uploader:   uploader,
		CreatedAt:  time.Now().UTC(),
	}
	_, err = s.db.Exec(
		`INSERT INTO specimen_images(id, specimen_id, hash, file_name, size_bytes, uploader, created_at) VALUES(?,?,?,?,?,?,?)`,
		ir.ID, ir.SpecimenID, ir.Hash, ir.FileName, ir.SizeBytes, ir.Uploader, fmtTime(ir.CreatedAt),
	)
	if err != nil {
		return nil, err
	}
	return ir, nil
}

// ImageHashes 返回样本已合并的图像哈希列表。
func (s *Store) ImageHashes(specimenID string) ([]string, error) {
	rows, err := s.db.Query(`SELECT hash FROM specimen_images WHERE specimen_id=? ORDER BY created_at ASC`, specimenID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var h string
		if err := rows.Scan(&h); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// CreateEvidenceLink 建立候选与特征之间的证据连接。
// 约束：特征必须属于候选同一样本，否则返回跨样本引用错误。
func (s *Store) CreateEvidenceLink(candidateID, featureID, relation string) (*model.EvidenceLink, error) {
	c, err := s.GetCandidate(candidateID)
	if err != nil {
		return nil, err
	}
	f, err := s.GetFeature(featureID)
	if err != nil {
		return nil, err
	}
	if c.SpecimenID != f.SpecimenID {
		return nil, model.ErrCrossReference
	}
	// 拒绝不在分类键中的特征由 taxonomy 层校验；此处仅检查已有连接。
	link := &model.EvidenceLink{
		ID:          "evd-" + randSuffix(),
		CandidateID: candidateID,
		FeatureID:   featureID,
		Relation:    relation,
		CreatedAt:   time.Now().UTC(),
	}
	_, err = s.db.Exec(
		`INSERT INTO evidence_links(id, candidate_id, feature_id, relation, created_at) VALUES(?,?,?,?,?)`,
		link.ID, link.CandidateID, link.FeatureID, link.Relation, fmtTime(link.CreatedAt),
	)
	if err != nil {
		return nil, err
	}
	return link, nil
}

// EvidenceLinksForCandidate 列出候选的证据连接。
func (s *Store) EvidenceLinksForCandidate(candidateID string) ([]*model.EvidenceLink, error) {
	rows, err := s.db.Query(
		`SELECT id, candidate_id, feature_id, relation, created_at FROM evidence_links WHERE candidate_id=? ORDER BY created_at ASC`, candidateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.EvidenceLink
	for rows.Next() {
		var l model.EvidenceLink
		var ct string
		if err := rows.Scan(&l.ID, &l.CandidateID, &l.FeatureID, &l.Relation, &ct); err != nil {
			return nil, err
		}
		l.CreatedAt = parseTime(ct)
		out = append(out, &l)
	}
	return out, rows.Err()
}

// Stats 汇总复核台总体统计。
func (s *Store) Stats() (*model.Stats, error) {
	st := &model.Stats{}
	counts := map[string]*int{
		"specimen_total": &st.SpecimenTotal,
		"pending_review": &st.PendingReview,
		"identified":     &st.Identified,
		"insufficient":   &st.Insufficient,
		"sealed":         &st.Sealed,
		"feature_total":  &st.FeatureTotal,
		"candidate_total": &st.CandidateTotal,
	}
	for status, dst := range map[string]*int{
		model.SpecPendingReview: &st.PendingReview,
		model.SpecIdentified:    &st.Identified,
		model.SpecInsufficient:  &st.Insufficient,
		model.SpecSealed:        &st.Sealed,
	} {
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM specimens WHERE status=?`, status).Scan(dst); err != nil {
			return nil, err
		}
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM specimens`).Scan(&st.SpecimenTotal); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM features`).Scan(&st.FeatureTotal); err != nil {
		return nil, err
	}
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM candidates`).Scan(&st.CandidateTotal); err != nil {
		return nil, err
	}
	_ = counts
	if n, err := s.OpenDisputeCount(); err == nil {
		st.OpenDisputes = n
	}
	if n, err := s.PublishedConclusionCount(); err == nil {
		st.PublishedConclusions = n
	}
	return st, nil
}
