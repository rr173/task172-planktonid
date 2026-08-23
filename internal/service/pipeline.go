package service

import (
	"task172-planktonid/internal/model"
)

// InferRound 对样本执行一轮分类键推断，返回新增候选与推断说明。
func (s *Service) InferRound(specimenID, keyID string) ([]*model.TaxonCandidate, []string, error) {
	return s.Taxonomy.Infer(specimenID, keyID)
}

// NewKeyRound 发布新分类键版本并为样本启动新推断轮次：
//   - 旧版本键保持不可变（历史结论快照不受影响）；
//   - 已发布结论标记为 superseded（历史仍可回溯）；
//   - 样本回到待观察，允许新一轮观察与推断。
func (s *Service) NewKeyRound(specimenID, keyID string, in model.CreateKeyVersionInput) (*model.ClassificationKey, []*model.TaxonCandidate, error) {
	key, err := s.Taxonomy.NewVersion(keyID, in)
	if err != nil {
		return nil, nil, err
	}
	// 替代既有已发布结论。
	pub, err := s.Conclusion.LatestPublished(specimenID)
	if err == nil && pub != nil && pub.Status == model.ConcPublished {
		if _, err := s.Conclusion.Supersede(pub.ID, "system:new-key-round"); err != nil {
			return key, nil, err
		}
	}
	// 样本绑定新发布的键版本（绑定到新版本而非回退），回到待观察以启动新一轮。
	if _, err := s.Specimens.BindKeyVersion(specimenID, key.Version, "system:new-key-round"); err != nil {
		return key, nil, err
	}
	cands, notes, err := s.Taxonomy.Infer(specimenID, keyID)
	if err != nil {
		return key, nil, err
	}
	_ = notes
	return key, cands, nil
}
