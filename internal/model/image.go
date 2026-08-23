package model

import "time"

// ImageRef 是样本图像引用：以 SHA-256 哈希去重。
// 同一哈希重复上传不会新建记录，而是合并到同一样本候选。
type ImageRef struct {
	ID         string    `json:"id"`
	SpecimenID string    `json:"specimen_id"`
	Hash       string    `json:"hash"`
	FileName   string    `json:"file_name"`
	SizeBytes  int64     `json:"size_bytes"`
	Uploader   string    `json:"uploader"`
	CreatedAt  time.Time `json:"created_at"`
}

// EvidenceLink 是候选与特征之间的证据连接（支持/排除）。
// 约束：特征与候选必须属于同一样本，跨样本引用被拒绝。
type EvidenceLink struct {
	ID          string    `json:"id"`
	CandidateID string    `json:"candidate_id"`
	FeatureID   string    `json:"feature_id"`
	Relation    string    `json:"relation"` // supporting | excluding
	CreatedAt   time.Time `json:"created_at"`
}

// 证据关系常量。
const (
	RelSupporting = "supporting"
	RelExcluding  = "excluding"
)

// Stats 是复核台的总体统计。
type Stats struct {
	SpecimenTotal      int `json:"specimen_total"`
	PendingReview      int `json:"pending_review"`
	Identified         int `json:"identified"`
	Insufficient       int `json:"insufficient"`
	Sealed             int `json:"sealed"`
	FeatureTotal       int `json:"feature_total"`
	CandidateTotal     int `json:"candidate_total"`
	OpenDisputes       int `json:"open_disputes"`
	PublishedConclusions int `json:"published_conclusions"`
}
