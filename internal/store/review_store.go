package store

import (
	"database/sql"
	"time"

	"task172-planktonid/internal/model"
)

// CreateOpinion 记录复核意见。同一复核者对同一候选只能提交一次
// （UNIQUE(candidate_id, reviewer)），重复提交返回冲突。
func (s *Store) CreateOpinion(candidateID string, in model.SubmitReviewInput) (*model.ReviewOpinion, error) {
	o := &model.ReviewOpinion{
		ID:          "opn-" + randSuffix(),
		CandidateID: candidateID,
		Reviewer:    in.By,
		Verdict:     in.Verdict,
		Reason:      in.Reason,
		CreatedAt:   time.Now().UTC(),
	}
	_, err := s.db.Exec(
		`INSERT INTO review_opinions(id, candidate_id, reviewer, verdict, reason, created_at) VALUES(?,?,?,?,?,?)`,
		o.ID, o.CandidateID, o.Reviewer, o.Verdict, o.Reason, fmtTime(o.CreatedAt),
	)
	if err != nil {
		return nil, err
	}
	return o, nil
}

// ListOpinions 列出候选的全部复核意见。
func (s *Store) ListOpinions(candidateID string) ([]*model.ReviewOpinion, error) {
	rows, err := s.db.Query(
		`SELECT id, candidate_id, reviewer, verdict, reason, created_at FROM review_opinions WHERE candidate_id=? ORDER BY created_at ASC`, candidateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.ReviewOpinion
	for rows.Next() {
		var o model.ReviewOpinion
		var ct string
		if err := rows.Scan(&o.ID, &o.CandidateID, &o.Reviewer, &o.Verdict, &o.Reason, &ct); err != nil {
			return nil, err
		}
		o.CreatedAt = parseTime(ct)
		out = append(out, &o)
	}
	return out, rows.Err()
}

// CreateDispute 生成争议（两名复核者结论相反时）。
func (s *Store) CreateDispute(candidateID, opinionA, opinionB, verdictA, verdictB string) (*model.Dispute, error) {
	d := &model.Dispute{
		ID:          "dsp-" + randSuffix(),
		CandidateID: candidateID,
		OpinionA:    opinionA,
		OpinionB:    opinionB,
		VerdictA:    verdictA,
		VerdictB:    verdictB,
		Status:      model.DisputeResolved,
		CreatedAt:   time.Now().UTC(),
	}
	_, err := s.db.Exec(
		`INSERT INTO disputes(id, candidate_id, opinion_a, opinion_b, verdict_a, verdict_b, status, arbitrator, resolution, created_at, resolved_at)
		 VALUES(?,?,?,?,?,?,?,'','',?,NULL)`,
		d.ID, d.CandidateID, d.OpinionA, d.OpinionB, d.VerdictA, d.VerdictB, d.Status, fmtTime(d.CreatedAt),
	)
	if err != nil {
		return nil, err
	}
	return d, nil
}

// OpenDisputeForCandidate 返回候选未决争议（无则 nil）。
func (s *Store) OpenDisputeForCandidate(candidateID string) (*model.Dispute, error) {
	row := s.db.QueryRow(
		`SELECT id, candidate_id, opinion_a, opinion_b, verdict_a, verdict_b, status, arbitrator, resolution, created_at, resolved_at
		 FROM disputes WHERE candidate_id=? AND status=? LIMIT 1`, candidateID, model.DisputeOpen)
	d, err := scanDispute(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

// ListDisputes 分页列出争议，可按状态过滤。
func (s *Store) ListDisputes(status string, page model.Page) ([]*model.Dispute, int, error) {
	page = page.Normalize()
	where := ""
	args := []any{}
	if status != "" {
		where = " WHERE status=?"
		args = append(args, status)
	}
	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM disputes"+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	q := "SELECT id, candidate_id, opinion_a, opinion_b, verdict_a, verdict_b, status, arbitrator, resolution, created_at, resolved_at FROM disputes" +
		where + " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	args = append(args, page.Limit, page.Offset)
	rows, err := s.db.Query(q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []*model.Dispute
	for rows.Next() {
		d, err := scanDispute(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, total, rows.Err()
}

// ResolveDispute 裁定争议（resolved/dismissed）。
func (s *Store) ResolveDispute(id, arbitrator, resolution, target string) (*model.Dispute, error) {
	d, err := s.GetDispute(id)
	if err != nil {
		return nil, err
	}
	if d.Status != model.DisputeOpen {
		return nil, model.ErrInvalidState
	}
	now := time.Now().UTC()
	d.Status = target
	d.Arbitrator = arbitrator
	d.Resolution = resolution
	_, err = s.db.Exec(
		`UPDATE disputes SET status=?, arbitrator=?, resolution=?, resolved_at=? WHERE id=?`,
		d.Status, d.Arbitrator, d.Resolution, fmtTime(now), id,
	)
	if err != nil {
		return nil, err
	}
	s.AppendAudit("dispute", id, model.DisputeOpen, target, arbitrator, "arbitrate:"+resolution)
	return d, nil
}

// GetDispute 取争议详情。
func (s *Store) GetDispute(id string) (*model.Dispute, error) {
	row := s.db.QueryRow(
		`SELECT id, candidate_id, opinion_a, opinion_b, verdict_a, verdict_b, status, arbitrator, resolution, created_at, resolved_at FROM disputes WHERE id=?`, id)
	d, err := scanDispute(row)
	if err == sql.ErrNoRows {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

// scanDispute 从行扫描争议。
func scanDispute(scanner interface {
	Scan(dest ...any) error
}) (*model.Dispute, error) {
	var d model.Dispute
	var ct, ra sql.NullString
	if err := scanner.Scan(&d.ID, &d.CandidateID, &d.OpinionA, &d.OpinionB, &d.VerdictA, &d.VerdictB, &d.Status, &d.Arbitrator, &d.Resolution, &ct, &ra); err != nil {
		return nil, err
	}
	d.CreatedAt = parseTime(ct.String)
	if ra.Valid {
		t := parseTime(ra.String)
		d.ResolvedAt = &t
	}
	return &d, nil
}

// OpenDisputeCount 返回未决争议数量。
func (s *Store) OpenDisputeCount() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM disputes WHERE status=?`, model.DisputeOpen).Scan(&n)
	return n, err
}
