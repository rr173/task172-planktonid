package evidence

import (
	"fmt"

	"task172-planktonid/internal/model"
)

// Explanation 是候选证据树的单条解释。
type Explanation struct {
	Relation string `json:"relation"` // supporting | excluding
	Feature  string `json:"feature"`  // 特征标签
	Kind     string `json:"kind"`     // 特征类型
	Detail   string `json:"detail"`   // 证据细节（测量/范围/标注）
}

// Explain 生成候选的支持/排除证据树：把证据连接、特征与测量
// 组织为可逐项复核的解释列表。
func (s *Service) Explain(candidateID string) ([]Explanation, error) {
	c, err := s.st.GetCandidate(candidateID)
	if err != nil {
		return nil, err
	}
	links, err := s.st.EvidenceLinksForCandidate(candidateID)
	if err != nil {
		return nil, err
	}
	out := make([]Explanation, 0, len(links))
	for _, l := range links {
		f, err := s.st.GetFeature(l.FeatureID)
		if err != nil {
			continue
		}
		detail := f.Description
		if len(f.Measurements) > 0 {
			ms := f.Measurements[0]
			detail = fmt.Sprintf("%s: %.2f %s", detail, ms.Value, ms.Unit)
		}
		out = append(out, Explanation{
			Relation: l.Relation,
			Feature:  f.Label,
			Kind:     f.Kind,
			Detail:   detail,
		})
	}
	// 未显式建链时，从候选的支持/排除特征 ID 补齐解释。
	known := map[string]bool{}
	for _, l := range links {
		known[l.FeatureID] = true
	}
	for _, fid := range append(append([]string{}, c.SupportFeats...), c.ExcludeFeats...) {
		if known[fid] {
			continue
		}
		f, err := s.st.GetFeature(fid)
		if err != nil {
			continue
		}
		rel := model.RelSupporting
		if contains(c.ExcludeFeats, fid) && !contains(c.SupportFeats, fid) {
			rel = model.RelExcluding
		}
		out = append(out, Explanation{Relation: rel, Feature: f.Label, Kind: f.Kind, Detail: f.Description})
	}
	return out, nil
}

// ConflictReport 汇总同一样本内的测量冲突。
type ConflictReport struct {
	FeatureID string   `json:"feature_id"`
	Label     string   `json:"label"`
	Units     []string `json:"units"`
	Note      string   `json:"note"`
}

// Conflicts 扫描样本全部特征，返回存在测量单位冲突的特征。
func (s *Service) Conflicts(specimenID string) ([]ConflictReport, error) {
	feats, err := s.st.ListFeatures(specimenID)
	if err != nil {
		return nil, err
	}
	var out []ConflictReport
	for _, f := range feats {
		unitSet := map[string]bool{}
		for _, m := range f.Measurements {
			unitSet[m.Unit] = true
		}
		if len(unitSet) > 1 {
			var units []string
			for u := range unitSet {
				units = append(units, u)
			}
			out = append(out, ConflictReport{
				FeatureID: f.ID,
				Label:     f.Label,
				Units:     units,
				Note:      "测量单位冲突，特征标记为 measurement_conflict",
			})
		}
	}
	return out, nil
}

// contains 是字符串切片包含判断。
func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
