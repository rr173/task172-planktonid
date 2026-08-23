// Package evidence 实现证据模块：解释形态特征对分类候选的
// 支持/排除关系，检测测量冲突，并把证据连接持久化。
package evidence

import (
	"task172-planktonid/internal/model"
	"task172-planktonid/internal/store"
)

// Service 提供证据领域的业务操作。
type Service struct {
	st *store.Store
}

// New 创建证据服务。
func New(st *store.Store) *Service { return &Service{st: st} }

// AddFeature 为样本添加形态特征。特征类型必须存在于当前分类键，
// 否则返回"拒绝不在分类键中的特征"错误。
func (s *Service) AddFeature(specimenID string, in model.CreateFeatureInput, keyID string) (*model.MorphologicalFeature, error) {
	if !model.ValidFeatureKind(in.Kind) {
		return nil, model.ErrUnknownFeature
	}
	sp, err := s.st.GetSpecimen(specimenID)
	if err != nil {
		return nil, err
	}
	key, err := s.st.GetKey(keyID, sp.KeyVersion)
	if err != nil {
		return nil, err
	}
	if !key.HasKind(in.Kind) {
		return nil, model.ErrUnknownFeature
	}
	return s.st.CreateFeature(specimenID, in)
}

// ListFeatures 列出样本特征。
func (s *Service) ListFeatures(specimenID string) ([]*model.MorphologicalFeature, error) {
	return s.st.ListFeatures(specimenID)
}

// AddMeasurement 添加测量值；若与同特征既有测量单位冲突，
// 把特征状态置为测量冲突并返回该状态。
func (s *Service) AddMeasurement(featureID string, in model.AddMeasurementInput) (*model.Measurement, bool, error) {
	f, err := s.st.GetFeature(featureID)
	if err != nil {
		return nil, false, err
	}
	if f.Status == model.FeatMeasurementConflict {
		// 已处于冲突状态，仍允许追加测量用于复核。
	}
	unit := model.NormalizeUnit(in.Unit)
	for _, m := range f.Measurements {
		if m.Unit != unit {
			// 单位冲突：标记并返回冲突提示。
			if f.Status != model.FeatMeasurementConflict {
				_, _ = s.st.AnnotateFeature(featureID, model.AnnotateInput{
					Status: model.FeatMeasurementConflict,
					By:     in.Measurer,
					Note:   "测量单位冲突: " + m.Unit + " vs " + unit,
				})
			}
			m, err := s.st.AddMeasurement(featureID, in)
			return m, true, err
		}
	}
	m, err := s.st.AddMeasurement(featureID, in)
	return m, false, err
}

// Annotate 标注特征为支持/排除（标注状态必须合法）。
func (s *Service) Annotate(featureID string, in model.AnnotateInput) (*model.MorphologicalFeature, error) {
	switch in.Status {
	case model.FeatSupporting, model.FeatExcluding:
	case model.FeatMeasurementConflict, model.FeatUnannotated:
	default:
		return nil, ErrInvalidAnnotation
	}
	return s.st.AnnotateFeature(featureID, in)
}

// LinkEvidence 把特征连接为候选的支持/排除证据（跨样本引用被拒绝）。
// relation 必须是 supporting/excluding；特征必须属于候选同一样本，
// 跨样本引用由 store 层 CreateEvidenceLink 拒绝并返回 ErrCrossReference。
func (s *Service) LinkEvidence(candidateID, featureID, relation string) (*model.EvidenceLink, error) {
	switch relation {
	case model.RelSupporting, model.RelExcluding:
	default:
		return nil, ErrInvalidAnnotation
	}
	return s.st.CreateEvidenceLink(candidateID, featureID, relation)
}

// EvidenceForCandidate 返回候选的证据连接。
func (s *Service) EvidenceForCandidate(candidateID string) ([]*model.EvidenceLink, error) {
	return s.st.EvidenceLinksForCandidate(candidateID)
}
