package conclusion

import (
	"task172-planktonid/internal/model"
)

// Publish 发布结论：draft -> reviewed -> published。
// 发布前再次冻结快照（覆盖草案期的快照为最终证据），
// 发布后结论不可变，仅可被新轮次替代（superseded）。
func (s *Service) Publish(id, by string) (*model.Conclusion, error) {
	c, err := s.st.GetConclusion(id)
	if err != nil {
		return nil, err
	}
	if c.Status == model.ConcDraft {
		// 草案 -> 已复核（本人确认证据完备）。
		if _, err := s.st.SetConclusionStatus(id, model.ConcReviewed, by); err != nil {
			return nil, err
		}
	}
	// 复核 -> 发布：冻结最终快照。冻结快照绑定结论自身的键版本，
	// 即发布当时样本已绑定的键版本（与 Draft 期一致）；分类键后续
	// 发布新版本只产生新轮次，历史快照保持原键版本不变。
	fresh, err := s.BuildSnapshot(c.SpecimenID, c.KeyVersion)
	if err != nil {
		return nil, err
	}
	if err := s.st.UpdateConclusionSnapshot(id, fresh); err != nil {
		return nil, err
	}
	pub, err := s.st.SetConclusionStatus(id, model.ConcPublished, by)
	if err != nil {
		return nil, err
	}
	// 样本状态推进：待复核 -> 已鉴定（发布即鉴定）。
	sp, err := s.st.GetSpecimen(c.SpecimenID)
	if err != nil {
		return pub, nil
	}
	if sp.Status == model.SpecPendingReview {
		if _, err := s.st.SetSpecimenStatus(sp.ID, model.SpecIdentified, by, "结论发布"); err != nil {
			return pub, nil
		}
	}
	return pub, nil
}

// Supersede 替代已发布结论（新轮次）。旧结论标记 superseded，
// 但其快照与键版本保持原样（历史回溯仍可读到原始证据）。
func (s *Service) Supersede(id, by string) (*model.Conclusion, error) {
	return s.st.SetConclusionStatus(id, model.ConcSuperseded, by)
}

// History 返回样本的结论时间线：全部结论按创建时间倒序。
func (s *Service) History(specimenID string) ([]*model.Conclusion, error) {
	return s.st.ConclusionsForSpecimen(specimenID)
}
