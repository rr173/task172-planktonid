package review

import (
	"task172-planktonid/internal/model"
)

// Arbitrate 由第三方裁定未决争议：争议转为 resolved，
// 候选按裁定结论流转（confirm -> confirmed；reject -> rejected；
// downgrade -> 回待复核）。
func (s *Service) Arbitrate(disputeID string, in model.ArbitrateInput) (*model.Dispute, *model.TaxonCandidate, error) {
	if in.Arbitrator == "" || !model.ValidVerdict(in.Resolution) {
		return nil, nil, ErrInvalidReview
	}
	d, err := s.st.GetDispute(disputeID)
	if err != nil {
		return nil, nil, err
	}
	// 只有未决争议可裁定，已裁定（resolved/dismissed）禁止重复裁定。
	if d.Status != model.DisputeOpen {
		return nil, nil, model.ErrInvalidState
	}
	resolved, err := s.st.ResolveDispute(disputeID, in.Arbitrator, in.Resolution, model.DisputeResolved)
	if err != nil {
		return nil, nil, err
	}
	var to string
	switch model.ReviewVerdict(in.Resolution) {
	case model.VerdictConfirm:
		to = model.CandConfirmed
	case model.VerdictReject:
		to = model.CandRejected
	case model.VerdictDowngrade:
		to = model.CandPendingReview
	}
	if to == "" {
		return resolved, nil, nil
	}
	c, err := s.st.SetCandidateStatus(d.CandidateID, to, in.Arbitrator,
		"争议裁定: "+in.Resolution)
	if err != nil {
		return resolved, nil, err
	}
	return resolved, c, nil
}

// Dismiss 撤销争议（如裁定方认为争议无效），候选状态不变。
func (s *Service) Dismiss(disputeID, arbitrator, note string) (*model.Dispute, error) {
	if arbitrator == "" {
		return nil, ErrInvalidReview
	}
	return s.st.ResolveDispute(disputeID, arbitrator, "dismissed:"+note, model.DisputeDismissed)
}

// ListDisputes 分页列出争议。
func (s *Service) ListDisputes(status string, page model.Page) ([]*model.Dispute, int, error) {
	return s.st.ListDisputes(status, page)
}
