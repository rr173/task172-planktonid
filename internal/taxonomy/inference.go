package taxonomy

import (
	"fmt"
	"sort"

	"task172-planktonid/internal/model"
)

// Inference 是一次推断的输入输出载体。
type Inference struct {
	SpecimenID string
	Key        *model.ClassificationKey
	Features   []*model.MorphologicalFeature
}

// Engine 是分类键推断引擎：把样本特征与键规则对照，
// 产出候选列表并解释支持/排除证据。
type Engine struct{}

// NewEngine 创建推断引擎。
func NewEngine() *Engine { return &Engine{} }

// Run 对样本执行推断，返回按得分降序的候选。
//
// 判定规则：
//   - 命中 >=2 条支持特征且无排除 → 候选状态 plausible（可能）；
//   - 任一支持特征的测量值超出键范围（超界）→ 候选降级为 pending_review（待复核）；
//   - 命中排除特征 → 直接 rejected（拒绝）。
func (e *Engine) Run(in Inference) ([]*model.TaxonCandidate, []string, error) {
	if in.Key == nil || len(in.Key.Rules) == 0 {
		return nil, nil, ErrInvalidKey
	}
	var out []*model.TaxonCandidate
	var notes []string
	for _, rule := range in.Key.Rules {
		feat := evaluateRule(in.Features, rule)
		if feat.supportCount == 0 && feat.excludeCount == 0 {
			// 无任何命中：该分类单元不进入候选。
			continue
		}
		var status string
		reason := fmt.Sprintf("支持特征 %d 条, 排除特征 %d 条", feat.supportCount, feat.excludeCount)
		switch {
		case feat.excludeCount > 0:
			status = model.CandRejected
			reason = "命中排除特征: " + feat.excludedKinds()
		case feat.outOfRange:
			status = model.CandPendingReview
			reason = "测量值超界, 由可能降级为待复核: " + feat.rangeNote
			notes = append(notes, reason)
		case feat.supportCount >= 2:
			status = model.CandPlausible
		default:
			status = model.CandPendingReview
			reason = "支持证据不足(仅 " + fmt.Sprintf("%d", feat.supportCount) + " 条), 待复核"
		}
		c := &model.TaxonCandidate{
			SpecimenID:   in.SpecimenID,
			Taxon:        rule.Taxon,
			KeyVersion:   in.Key.Version,
			Status:       status,
			Score:        float64(feat.supportCount)*2 - float64(feat.excludeCount),
			SupportFeats: feat.supportIDs,
			ExcludeFeats: feat.excludeIDs,
			Reason:       reason,
		}
		out = append(out, c)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out, notes, nil
}

// ruleEval 是单条键规则对样本特征的评估结果。
type ruleEval struct {
	supportIDs  []string
	excludeIDs  []string
	supportCount int
	excludeCount int
	outOfRange  bool
	rangeNote   string
}

// evaluateRule 把样本特征对照一条规则。
func evaluateRule(features []*model.MorphologicalFeature, rule model.KeyRule) ruleEval {
	var ev ruleEval
	supports := map[string]bool{}
	excludes := map[string]bool{}
	for _, k := range rule.SupportKinds {
		supports[k] = true
	}
	for _, k := range rule.ExcludeKinds {
		excludes[k] = true
	}
	for _, f := range features {
		switch {
		case supports[f.Kind]:
			ev.supportIDs = append(ev.supportIDs, f.ID)
			ev.supportCount++
			// 该特征如有测量，检查是否超界。
			if note, bad := checkRange(f, rule); bad {
				ev.outOfRange = true
				ev.rangeNote = note
			}
		case excludes[f.Kind]:
			ev.excludeIDs = append(ev.excludeIDs, f.ID)
			ev.excludeCount++
		}
	}
	return ev
}

// checkRange 校验支持特征的测量值是否落在键的期望区间内。
func checkRange(f *model.MorphologicalFeature, rule model.KeyRule) (string, bool) {
	if len(f.Measurements) == 0 {
		return "", false
	}
	for _, rg := range rule.Ranges {
		if rg.Kind != f.Kind {
			continue
		}
		for _, m := range f.Measurements {
			// 测量值先按其原始单位换算为微米，再与键的微米区间比较。
			// 毫米测量必须遵循微米范围：未换算直接比较会让
			// 1 mm 被当作 1 µm，静默漏判超界。
			v := ToMicron(m.Value, m.Unit)
			if v < rg.Min || v > rg.Max {
				return fmt.Sprintf("%s 测量 %s = %.2f %s (= %.2f µm) 超出 [%.2f, %.2f]",
					f.Label, rg.Kind, m.Value, m.Unit, v, rg.Min, rg.Max), true
			}
		}
	}
	return "", false
}

// excludedKinds 返回排除特征的类型列表（用于证据解释）。
func (ev ruleEval) excludedKinds() string {
	if len(ev.excludeIDs) == 0 {
		return "无"
	}
	return fmt.Sprintf("%d 条", ev.excludeCount)
}
