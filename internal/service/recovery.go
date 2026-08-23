package service

import (
	"log"

	"task172-planktonid/internal/model"
)

// RecoveryReport 是重启恢复的摘要：恢复的待复核候选与待复核样本。
type RecoveryReport struct {
	RestoredCandidates []string `json:"restored_candidates"`
	RestoredSpecimens  []string `json:"restored_specimens"`
}

// Recover 在服务启动时执行重启恢复：
//  1. 恢复所有 pending_review 候选（未完成推断/复核队列）；
//  2. 恢复所有 pending_review 样本（复核队列中的观察卡）。
//
// 该操作幂等，可安全地重复调用。
func (s *Service) Recover() (*RecoveryReport, error) {
	report := &RecoveryReport{}
	cands, err := s.Store.PendingReviewCandidates()
	if err != nil {
		return nil, err
	}
	for _, c := range cands {
		report.RestoredCandidates = append(report.RestoredCandidates, c.SpecimenID)
	}
	spcs, _, err := s.Store.ListSpecimens(model.SpecPendingReview, model.Page{Limit: 500, Offset: 0})
	if err != nil {
		return nil, err
	}
	for _, sp := range spcs {
		report.RestoredSpecimens = append(report.RestoredSpecimens, sp.ID)
	}
	if len(report.RestoredCandidates) > 0 || len(report.RestoredSpecimens) > 0 {
		log.Printf("recovery: %d pending candidates, %d pending specimens restored",
			len(report.RestoredCandidates), len(report.RestoredSpecimens))
	}
	return report, nil
}
