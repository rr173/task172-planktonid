package model

import "time"

// TaxonCandidate 是推断引擎为样本产出的候选分类单元。
// 状态：pending_inference(待推断) -> plausible(可能) -> pending_review(待复核)
// plausible -> confirmed(已确认) | rejected(已拒绝)
// pending_review -> confirmed | rejected | plausible(降级保留)
type TaxonCandidate struct {
	ID            string    `json:"id"`
	SpecimenID    string    `json:"specimen_id"`
	Taxon         string    `json:"taxon"`
	KeyVersion    int       `json:"key_version"`
	Status        string    `json:"status"`
	Score         float64   `json:"score"`
	SupportFeats  []string  `json:"support_feats"`
	ExcludeFeats  []string  `json:"exclude_feats"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// 候选状态常量。
const (
	CandPendingInference = "pending_inference"
	CandPlausible        = "plausible"
	CandPendingReview    = "pending_review"
	CandConfirmed        = "confirmed"
	CandRejected         = "rejected"
)

// CandidateStates 返回候选合法状态集合。
func CandidateStates() []string {
	return []string{CandPendingInference, CandPlausible, CandPendingReview, CandConfirmed, CandRejected}
}

// CanTransition 判断候选状态机是否允许 from -> to。
func (c *TaxonCandidate) CanTransition(to string) bool {
	switch c.Status {
	case CandPendingInference:
		return to == CandPlausible || to == CandPendingReview || to == CandRejected
	case CandPlausible:
		return to == CandConfirmed || to == CandRejected || to == CandPendingReview
	case CandPendingReview:
		return to == CandConfirmed || to == CandRejected || to == CandPlausible
	}
	return false
}

// AddSupport 追加一条支持特征（幂等）。
func (c *TaxonCandidate) AddSupport(featID string) {
	if c.Contains(c.SupportFeats, featID) {
		return
	}
	c.SupportFeats = append(c.SupportFeats, featID)
}

// AddExclude 追加一条排除特征（幂等）。
func (c *TaxonCandidate) AddExclude(featID string) {
	if c.Contains(c.ExcludeFeats, featID) {
		return
	}
	c.ExcludeFeats = append(c.ExcludeFeats, featID)
}

// Contains 是字符串切片包含判断工具。
func (c *TaxonCandidate) Contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// InferResult 是推断引擎的一次输出：候选 + 命中规则解释。
type InferResult struct {
	Candidate *TaxonCandidate `json:"candidate"`
	Matched   []string        `json:"matched_rules"`
	Conflicts []string        `json:"conflicts"`
}
