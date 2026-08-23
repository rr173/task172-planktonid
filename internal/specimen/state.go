package specimen

import "task172-planktonid/internal/model"

// State 提供样本状态机的只读视图，供 UI 与审计展示。
type State struct {
	Current string   `json:"current"`
	Allowed []string `json:"allowed"`
	Label   string   `json:"label"`
}

// StateLabel 将状态码映射为中文标签。
func StateLabel(s string) string {
	switch s {
	case model.SpecPendingObservation:
		return "待观察"
	case model.SpecPendingReview:
		return "待复核"
	case model.SpecIdentified:
		return "已鉴定"
	case model.SpecInsufficient:
		return "证据不足"
	case model.SpecSealed:
		return "已封存"
	}
	return s
}

// Describe 返回样本当前状态与允许的流转目标。
func Describe(sp *model.Specimen) State {
	st := State{Current: sp.Status, Label: StateLabel(sp.Status)}
	switch sp.Status {
	case model.SpecPendingObservation:
		st.Allowed = []string{model.SpecPendingReview, model.SpecSealed}
	case model.SpecPendingReview:
		st.Allowed = []string{model.SpecIdentified, model.SpecInsufficient, model.SpecSealed}
	}
	return st
}
