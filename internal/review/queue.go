package review

import (
	"task172-planktonid/internal/model"
)

// QueueItem 是待复核队列中的一行：样本 + 候选 + 未决争议数。
type QueueItem struct {
	Specimen  *model.Specimen       `json:"specimen"`
	Candidate *model.TaxonCandidate `json:"candidate"`
	Disputes  int                   `json:"open_disputes"`
}

// Queue 返回待复核队列：所有 pending_review 候选（重启后恢复），
// 按候选更新时间排序。
func (s *Service) Queue() ([]QueueItem, error) {
	cands, err := s.st.PendingReviewCandidates()
	if err != nil {
		return nil, err
	}
	out := make([]QueueItem, 0, len(cands))
	for _, c := range cands {
		sp, err := s.st.GetSpecimen(c.SpecimenID)
		if err != nil {
			continue
		}
		item := QueueItem{Specimen: sp, Candidate: c}
		if d, err := s.st.OpenDisputeForCandidate(c.ID); err == nil && d != nil {
			item.Disputes = 1
		}
		out = append(out, item)
	}
	return out, nil
}

// Opinions 返回候选的全部复核意见。
func (s *Service) Opinions(candidateID string) ([]*model.ReviewOpinion, error) {
	return s.st.ListOpinions(candidateID)
}
