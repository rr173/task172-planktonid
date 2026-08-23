package model

import "time"

// ReviewVerdict 是复核者对一个候选给出的结论。
type ReviewVerdict string

const (
	// VerdictConfirm 确认候选为鉴定结论。
	VerdictConfirm ReviewVerdict = "confirm"
	// VerdictDowngrade 降级候选（回到待复核或可能，需补充证据）。
	VerdictDowngrade ReviewVerdict = "downgrade"
	// VerdictReject 拒绝候选。
	VerdictReject ReviewVerdict = "reject"
)

// ValidVerdict 判断复核结论是否合法。
func ValidVerdict(v string) bool {
	switch ReviewVerdict(v) {
	case VerdictConfirm, VerdictDowngrade, VerdictReject:
		return true
	}
	return false
}

// ReviewOpinion 是单个复核者对候选的独立意见。
type ReviewOpinion struct {
	ID         string    `json:"id"`
	CandidateID string   `json:"candidate_id"`
	Reviewer   string    `json:"reviewer"`
	Verdict    string    `json:"verdict"`
	Reason     string    `json:"reason"`
	CreatedAt  time.Time `json:"created_at"`
}

// Dispute 是两名复核者结论相反时生成的争议，需第三方裁定。
// 状态：open -> resolved | dismissed
type Dispute struct {
	ID             string    `json:"id"`
	CandidateID    string    `json:"candidate_id"`
	OpinionA       string    `json:"opinion_a"`
	OpinionB       string    `json:"opinion_b"`
	VerdictA       string    `json:"verdict_a"`
	VerdictB       string    `json:"verdict_b"`
	Status         string    `json:"status"`
	Arbitrator     string    `json:"arbitrator,omitempty"`
	Resolution     string    `json:"resolution,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
}

// 争议状态常量。
const (
	DisputeOpen      = "open"
	DisputeResolved  = "resolved"
	DisputeDismissed = "dismissed"
)

// SubmitReviewInput 是提交复核意见的入参。
type SubmitReviewInput struct {
	Verdict string `json:"verdict"`
	Reason  string `json:"reason"`
	By      string `json:"by"`
}

// ArbitrateInput 是第三方裁定争议的入参。
type ArbitrateInput struct {
	Arbitrator string `json:"arbitrator"`
	// Resolution 取 confirm / downgrade / reject，作为争议的最终裁定。
	Resolution string `json:"resolution"`
}
