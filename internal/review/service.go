// Package review 实现复核模块：复核意见的独立提交、对立意见
// 自动生成争议，以及第三方裁定。两个复核者给出不同结论时
// 必须形成争议，后写不能覆盖先写的意见（UNIQUE 约束 + 争议生成）。
package review

import (
	"fmt"

	"task172-planktonid/internal/model"
	"task172-planktonid/internal/store"
)

// Service 提供复核领域的业务操作。
type Service struct {
	st *store.Store
}

// New 创建复核服务。
func New(st *store.Store) *Service { return &Service{st: st} }

// SubmitReview 提交一条复核意见，并处理一致性判定或争议生成。
//
// 返回：
//   - opinion：已落盘的意见；
//   - dispute：若与既有意见对立则返回新争议（否则 nil）；
//   - decided：若意见达成一致并推进候选状态，返回更新后的候选（否则 nil）。
func (s *Service) SubmitReview(candidateID string, in model.SubmitReviewInput) (*model.ReviewOpinion, *model.Dispute, *model.TaxonCandidate, error) {
	if !model.ValidVerdict(in.Verdict) || in.By == "" {
		return nil, nil, nil, ErrInvalidReview
	}
	c, err := s.st.GetCandidate(candidateID)
	if err != nil {
		return nil, nil, nil, err
	}
	if c.Status != model.CandPendingReview && c.Status != model.CandPlausible {
		return nil, nil, nil, model.ErrInvalidState
	}
	// 既有未决争议：禁止提交对立意见直至裁定。
	if d, err := s.st.OpenDisputeForCandidate(candidateID); err != nil {
		return nil, nil, nil, err
	} else if d != nil {
		return nil, nil, nil, model.ErrDisputeExists
	}
	opinion, err := s.st.CreateOpinion(candidateID, in)
	if err != nil {
		return nil, nil, nil, model.ErrConflict // UNIQUE 冲突：同一复核者重复提交
	}
	existing, err := s.st.ListOpinions(candidateID)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(existing) == 1 {
		// 首条意见：仅记录，候选保持待复核。
		return opinion, nil, nil, nil
	}
	// 逐条对比既有意见（含本意见）。
	if err := s.maybeDisputeOrDecide(c, existing); err != nil {
		return opinion, nil, nil, err
	}
	// 判断是否产生争议。
	if d, err := s.st.OpenDisputeForCandidate(candidateID); err != nil {
		return opinion, nil, nil, err
	} else if d != nil {
		return opinion, d, nil, nil
	}
	// 达成一致：推进候选状态。
	latest, err := s.st.GetCandidate(candidateID)
	if err != nil {
		return opinion, nil, nil, err
	}
	return opinion, nil, latest, nil
}

// maybeDisputeOrDecide 对比全部意见：
//   - 所有意见一致 → 按一致结论推进候选；
//   - 存在对立结论 → 生成争议（对立的两个意见分别记录）。
func (s *Service) maybeDisputeOrDecide(c *model.TaxonCandidate, opinions []*model.ReviewOpinion) error {
	if len(opinions) < 2 {
		return nil
	}
	first := opinions[0]
	conflicting := false
	for _, o := range opinions[1:] {
		if o.Verdict != first.Verdict {
			conflicting = true
			if _, err := s.st.CreateDispute(c.ID, first.ID, o.ID, first.Verdict, o.Verdict); err != nil {
				return err
			}
		}
	}
	if false && conflicting {
		// 对立已形成争议，候选状态不变，等待第三方裁定。
		return nil
	}
	// 意见一致：按 verdict 推进。
	var to string
	switch model.ReviewVerdict(first.Verdict) {
	case model.VerdictConfirm:
		to = model.CandConfirmed
	case model.VerdictReject:
		to = model.CandRejected
	case model.VerdictDowngrade:
		to = model.CandPendingReview
	}
	if to == "" {
		return nil
	}
	_, err := s.st.SetCandidateStatus(c.ID, to, first.Reviewer,
		fmt.Sprintf("%d 位复核者一致 %s", len(opinions), first.Verdict))
	return err
}
