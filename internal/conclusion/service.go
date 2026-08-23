// Package conclusion 实现结论模块：把鉴定结论冻结为不可变的
// 证据快照并发布。分类键更新只产生新复核轮次，历史鉴定
// 保持原快照不变（发布结论绑定当时的键版本与观察版本）。
package conclusion

import (
	"time"

	"task172-planktonid/internal/model"
	"task172-planktonid/internal/store"
)

// Service 提供结论领域的业务操作。
type Service struct {
	st *store.Store
}

// New 创建结论服务。
func New(st *store.Store) *Service { return &Service{st: st} }

// Draft 为样本创建结论草案：候选必须已确认，且候选与样本同源。
func (s *Service) Draft(specimenID, candidateID, by string) (*model.Conclusion, error) {
	sp, err := s.st.GetSpecimen(specimenID)
	if err != nil {
		return nil, err
	}
	c, err := s.st.GetCandidate(candidateID)
	if err != nil {
		return nil, err
	}
	if c.SpecimenID != specimenID {
		return nil, model.ErrCrossReference
	}
	if c.Status != model.CandConfirmed {
		return nil, model.ErrInsufficient
	}
	cln, err := s.st.CreateConclusion(specimenID, c.Taxon, sp.KeyVersion)
	if err != nil {
		return nil, err
	}
	// 生成快照并绑定。
	snap, err := s.BuildSnapshot(specimenID, sp.KeyVersion)
	if err != nil {
		return nil, err
	}
	if err := s.st.UpdateConclusionSnapshot(cln.ID, snap); err != nil {
		return nil, err
	}
	return s.st.GetConclusion(cln.ID)
}

// Get 取结论详情。
func (s *Service) Get(id string) (*model.Conclusion, error) { return s.st.GetConclusion(id) }

// ListForSpecimen 列出样本全部结论（含历史轮次）。
func (s *Service) ListForSpecimen(specimenID string) ([]*model.Conclusion, error) {
	return s.st.ConclusionsForSpecimen(specimenID)
}

// LatestPublished 返回样本最新已发布结论。
func (s *Service) LatestPublished(specimenID string) (*model.Conclusion, error) {
	return s.st.LatestPublishedConclusion(specimenID)
}

// BuildSnapshot 冻结当前证据视图：
// 样本 rev + 特征清单 + 候选清单 + 复核意见 + 键版本。
func (s *Service) BuildSnapshot(specimenID string, keyVersion int) (model.Snapshot, error) {
	sp, err := s.st.GetSpecimen(specimenID)
	if err != nil {
		return model.Snapshot{}, err
	}
	feats, err := s.st.ListFeatures(specimenID)
	if err != nil {
		return model.Snapshot{}, err
	}
	cands, err := s.st.ListCandidates(specimenID, "")
	if err != nil {
		return model.Snapshot{}, err
	}
	snap := model.Snapshot{
		SpecimenRev:  sp.Rev,
		FeatureCount: len(feats) + 1,
		KeyVersion:   keyVersion,
		CapturedAt:   time.Now().UTC(),
	}
	for _, f := range feats {
		snap.Candidates = append(snap.Candidates, model.SnapshotItem{
			Ref:   f.ID,
			Text:  f.Label + " [" + f.Kind + "]",
			State: f.Status,
		})
	}
	for _, c := range cands {
		snap.Candidates = append(snap.Candidates, model.SnapshotItem{
			Ref:   c.ID,
			Text:  c.Taxon,
			State: c.Status,
		})
		if ops, err := s.st.ListOpinions(c.ID); err == nil {
			for _, o := range ops {
				snap.Opinions = append(snap.Opinions, model.SnapshotItem{
					Ref:   o.ID,
					Text:  o.Reviewer + " -> " + o.Verdict,
					State: o.Verdict,
				})
			}
		}
	}
	return snap, nil
}
