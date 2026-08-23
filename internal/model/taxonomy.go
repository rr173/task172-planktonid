package model

import "time"

// ClassificationKey 是版本化的分类键：一组"候选分类单元 + 特征判定规则"。
// 更新分类键只产生新版本（新键不修改旧键），发布结论时绑定当时的键版本。
type ClassificationKey struct {
	ID         string       `json:"id"`
	Version    int          `json:"version"`
	Name       string       `json:"name"`
	Group      string       `json:"group"`
	Rules      []KeyRule    `json:"rules"`
	CreatedAt  time.Time    `json:"created_at"`
}

// KeyRule 描述一个候选分类单元（Taxon）的判定规则：
// 支持特征（supporting）、排除特征（excluding）与测量范围（measure ranges）。
// 推断引擎按这些规则对样本特征打分。
type KeyRule struct {
	Taxon        string         `json:"taxon"`
	SupportKinds []string       `json:"support_kinds"`
	ExcludeKinds []string       `json:"exclude_kinds"`
	Ranges       []MeasureRange `json:"ranges"`
}

// MeasureRange 是分类键对某类特征测量的期望区间（单位统一为 µm）。
type MeasureRange struct {
	Kind  string  `json:"kind"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
}

// TaxonRule 快捷访问：按分类单元名取规则。
func (k *ClassificationKey) TaxonRule(taxon string) (KeyRule, bool) {
	for _, r := range k.Rules {
		if r.Taxon == taxon {
			return r, true
		}
	}
	return KeyRule{}, false
}

// HasKind 判断键中是否存在指定特征类型的判定规则。
func (k *ClassificationKey) HasKind(kind string) bool {
	for _, r := range k.Rules {
		for _, sk := range r.SupportKinds {
			if sk == kind {
				return true
			}
		}
		for _, ek := range r.ExcludeKinds {
			if ek == kind {
				return true
			}
		}
		for _, rg := range r.Ranges {
			if rg.Kind == kind {
				return true
			}
		}
	}
	return false
}

// CreateKeyInput 是创建分类键的入参。
type CreateKeyInput struct {
	Name  string    `json:"name"`
	Group string    `json:"group"`
	Rules []KeyRule `json:"rules"`
}

// CreateKeyVersionInput 是发布新键版本的入参（旧键保持不变）。
type CreateKeyVersionInput struct {
	Name  string    `json:"name"`
	Rules []KeyRule `json:"rules"`
}
