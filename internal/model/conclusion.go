package model

import "time"

// Conclusion 是冻结的鉴定结论：绑定分类键版本与当时的证据快照。
// 状态：draft(草案) -> reviewed(已复核) -> published(已发布) -> superseded(已替代)
type Conclusion struct {
	ID              string    `json:"id"`
	SpecimenID      string    `json:"specimen_id"`
	Taxon           string    `json:"taxon"`
	KeyVersion      int       `json:"key_version"`
	Status          string    `json:"status"`
	Snapshot        Snapshot  `json:"snapshot"`
	CreatedAt       time.Time `json:"created_at"`
	PublishedAt     *time.Time `json:"published_at,omitempty"`
}

// 结论状态常量。
const (
	ConcDraft      = "draft"
	ConcReviewed   = "reviewed"
	ConcPublished  = "published"
	ConcSuperseded = "superseded"
)

// ConclusionStates 返回结论合法状态集合。
func ConclusionStates() []string {
	return []string{ConcDraft, ConcReviewed, ConcPublished, ConcSuperseded}
}

// Snapshot 是发布时的证据冻结快照：
// 观察版本（样本 rev）、特征集合、候选集合、复核意见与键版本。
// 发布后任何变更都不再影响已发布的快照。
type Snapshot struct {
	SpecimenRev  int64          `json:"specimen_rev"`
	FeatureCount int            `json:"feature_count"`
	Candidates   []SnapshotItem `json:"candidates"`
	Opinions     []SnapshotItem `json:"opinions"`
	KeyVersion   int            `json:"key_version"`
	CapturedAt   time.Time      `json:"captured_at"`
}

// SnapshotItem 是快照内的最小证据单元。
type SnapshotItem struct {
	Ref   string `json:"ref"`
	Text  string `json:"text"`
	State string `json:"state"`
}

// CreateConclusionInput 是生成结论草案的入参。
type CreateConclusionInput struct {
	Taxon string `json:"taxon"`
}
