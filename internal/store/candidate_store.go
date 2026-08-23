package store

import (
	"database/sql"
	"time"

	"task172-planktonid/internal/model"
)

// CreateCandidate 落盘推断引擎产出的候选。
func (s *Store) CreateCandidate(specimenID, taxon string, keyVersion int, score float64, support, exclude []string, reason string) (*model.TaxonCandidate, error) {
	c := &model.TaxonCandidate{
		ID:           "cnd-" + randSuffix(),
		SpecimenID:   specimenID,
		Taxon:        taxon,
		KeyVersion:   keyVersion,
		Status:       model.CandPendingInference,
		Score:        score,
		SupportFeats: support,
		ExcludeFeats: exclude,
		Reason:       reason,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
	sJSON, _ := marshal(c.SupportFeats)
	eJSON, _ := marshal(c.ExcludeFeats)
	_, err := s.db.Exec(
		`INSERT INTO candidates(id, specimen_id, taxon, key_version, status, score, support_json, exclude_json, reason, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		c.ID, c.SpecimenID, c.Taxon, c.KeyVersion, c.Status, c.Score, sJSON, eJSON, c.Reason, fmtTime(c.CreatedAt), fmtTime(c.UpdatedAt),
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

// GetCandidate 取候选（含特征列表）。
func (s *Store) GetCandidate(id string) (*model.TaxonCandidate, error) {
	row := s.db.QueryRow(
		`SELECT id, specimen_id, taxon, key_version, status, score, support_json, exclude_json, reason, created_at, updated_at FROM candidates WHERE id=?`, id)
	c, err := scanCandidate(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// ListCandidates 列出样本候选，可按状态过滤。
func (s *Store) ListCandidates(specimenID, status string) ([]*model.TaxonCandidate, error) {
	q := `SELECT id, specimen_id, taxon, key_version, status, score, support_json, exclude_json, reason, created_at, updated_at FROM candidates WHERE specimen_id=?`
	args := []any{specimenID}
	if status != "" {
		q += " AND status=?"
		args = append(args, status)
	}
	q += " ORDER BY score DESC"
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.TaxonCandidate
	for rows.Next() {
		c, err := scanCandidate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// SetCandidateStatus 候选状态机流转（含审计）。
func (s *Store) SetCandidateStatus(id, to, by, note string) (*model.TaxonCandidate, error) {
	c, err := s.GetCandidate(id)
	if err != nil {
		return nil, err
	}
	if !c.CanTransition(to) {
		return nil, model.ErrInvalidState
	}
	from := c.Status
	c.Status = to
	c.UpdatedAt = time.Now().UTC()
	if _, err := s.db.Exec(
		`UPDATE candidates SET status=?, updated_at=? WHERE id=?`, to, fmtTime(c.UpdatedAt), id,
	); err != nil {
		return nil, err
	}
	s.AppendAudit("candidate", id, from, to, by, note)
	return c, nil
}

// UpdateCandidateEvidence 更新候选的支持/排除特征列表与理由。
func (s *Store) UpdateCandidateEvidence(id string, support, exclude []string, reason string) error {
	sJSON, _ := marshal(support)
	eJSON, _ := marshal(exclude)
	_, err := s.db.Exec(
		`UPDATE candidates SET support_json=?, exclude_json=?, reason=?, updated_at=? WHERE id=?`,
		sJSON, eJSON, reason, fmtTime(time.Now().UTC()), id,
	)
	return err
}

// scanCandidate 从行扫描候选。
func scanCandidate(scanner interface {
	Scan(dest ...any) error
}) (*model.TaxonCandidate, error) {
	var c model.TaxonCandidate
	var sJSON, eJSON, ct, ut string
	if err := scanner.Scan(&c.ID, &c.SpecimenID, &c.Taxon, &c.KeyVersion, &c.Status, &c.Score, &sJSON, &eJSON, &c.Reason, &ct, &ut); err != nil {
		return nil, err
	}
	_ = unmarshal(sJSON, &c.SupportFeats)
	_ = unmarshal(eJSON, &c.ExcludeFeats)
	c.CreatedAt = parseTime(ct)
	c.UpdatedAt = parseTime(ut)
	return &c, nil
}

// PendingReviewCandidates 返回所有待复核候选（status=pending_review）：
// 即超界降级或支持证据不足、需复核者。重启后据此恢复未完成的复核队列。
// 注意：plausible（可能）候选为强候选，不属待复核集合，故不在此列。
func (s *Store) PendingReviewCandidates() ([]*model.TaxonCandidate, error) {
	rows, err := s.db.Query(
		`SELECT id, specimen_id, taxon, key_version, status, score, support_json, exclude_json, reason, created_at, updated_at
		 FROM candidates WHERE status=? ORDER BY updated_at ASC`, model.CandPendingReview)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.TaxonCandidate
	for rows.Next() {
		c, err := scanCandidate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
