// Package taxonomy 实现分类模块：分类键的版本化管理与
// 候选分类单元推断引擎。推断依据"特征支持 + 测量范围 + 排除特征"
// 对样本产出候选，并给出支持/排除证据解释。
package taxonomy

import (
	"task172-planktonid/internal/model"
	"task172-planktonid/internal/store"
)

// Service 提供分类键与推断的领域操作。
type Service struct {
	st *store.Store
}

// New 创建分类服务。
func New(st *store.Store) *Service { return &Service{st: st} }

// CreateKey 创建分类键（v1）。
func (s *Service) CreateKey(in model.CreateKeyInput) (*model.ClassificationKey, error) {
	if in.Name == "" || len(in.Rules) == 0 {
		return nil, ErrInvalidKey
	}
	return s.st.CreateKey(in)
}

// GetKey 取分类键（version<=0 取最新）。
func (s *Service) GetKey(id string, version int) (*model.ClassificationKey, error) {
	return s.st.GetKey(id, version)
}

// ListKeys 列出所有分类键。
func (s *Service) ListKeys() ([]*model.ClassificationKey, error) { return s.st.ListKeys() }

// NewVersion 发布新键版本（旧版本不可变，仅追加）。
func (s *Service) NewVersion(id string, in model.CreateKeyVersionInput) (*model.ClassificationKey, error) {
	if len(in.Rules) == 0 {
		return nil, ErrInvalidKey
	}
	return s.st.CreateKeyVersion(id, in)
}

// ValidateKey 校验规则合法性：支持/排除/范围的特征类型必须来自允许集合。
func ValidateKey(rules []model.KeyRule) error {
	for _, r := range rules {
		if r.Taxon == "" {
			return ErrInvalidKey
		}
		for _, k := range r.SupportKinds {
			if !model.ValidFeatureKind(k) {
				return ErrInvalidKey
			}
		}
		for _, k := range r.ExcludeKinds {
			if !model.ValidFeatureKind(k) {
				return ErrInvalidKey
			}
		}
		for _, rg := range r.Ranges {
			if !model.ValidFeatureKind(rg.Kind) || rg.Min > rg.Max {
				return ErrInvalidKey
			}
		}
	}
	return nil
}
