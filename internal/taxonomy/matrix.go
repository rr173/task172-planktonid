package taxonomy

import (
	"task172-planktonid/internal/model"
)

// Service 推断入口：把引擎产物持久化并返回。
func (s *Service) Infer(specimenID, keyID string) ([]*model.TaxonCandidate, []string, error) {
	sp, err := s.st.GetSpecimen(specimenID)
	if err != nil {
		return nil, nil, err
	}
	key, err := s.st.GetKey(keyID, sp.KeyVersion)
	if err != nil {
		return nil, nil, err
	}
	feats, err := s.st.ListFeatures(specimenID)
	if err != nil {
		return nil, nil, err
	}
	engine := NewEngine()
	cands, notes, err := engine.Run(Inference{
		SpecimenID: specimenID,
		Key:        key,
		Features:   feats,
	})
	if err != nil {
		return nil, nil, err
	}
	persisted := make([]*model.TaxonCandidate, 0, len(cands))
	for _, c := range cands {
		p, err := s.st.CreateCandidate(
			c.SpecimenID, c.Taxon, c.KeyVersion, c.Score,
			c.SupportFeats, c.ExcludeFeats, c.Reason,
		)
		if err != nil {
			return nil, nil, err
		}
		// 持久化后状态保持与推断一致。
		if c.Status != model.CandPendingInference {
			if _, err := s.st.SetCandidateStatus(p.ID, c.Status, "inference", c.Reason); err != nil {
				return nil, nil, err
			}
			p.Status = c.Status
		}
		persisted = append(persisted, p)
	}
	return persisted, notes, nil
}
