package model

import "time"

// Specimen 是鉴定流程的主对象：一次采集到的浮游生物样本。
// 状态机：
//
//	pending_observation(待观察) -> pending_review(待复核)
//	pending_review -> identified(已鉴定) | insufficient_evidence(证据不足) | sealed(已封存)
//	pending_observation -> sealed (研究中止封存)
//
// 已封存样本禁止直接编辑（特征、测量、复核均被拒绝）。
type Specimen struct {
	ID             string    `json:"id"`
	Researcher     string    `json:"researcher"`
	Station        string    `json:"station"`
	CollectedAt    time.Time `json:"collected_at"`
	DepthM         float64   `json:"depth_m"`
	SampleDesc     string    `json:"sample_desc"`
	Status         string    `json:"status"`
	ImageHashes    []string  `json:"image_hashes"`
	KeyVersion     int       `json:"key_version"`
	Rev            int64     `json:"rev"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Specimen 状态常量。
const (
	SpecPendingObservation = "pending_observation"
	SpecPendingReview      = "pending_review"
	SpecIdentified         = "identified"
	SpecInsufficient       = "insufficient_evidence"
	SpecSealed             = "sealed"
)

// SpecimenStates 返回合法状态集合，供校验与迁移使用。
func SpecimenStates() []string {
	return []string{SpecPendingObservation, SpecPendingReview, SpecIdentified, SpecInsufficient, SpecSealed}
}

// CanTransition 判断样本状态机是否允许 from -> to 的流转。
func (s *Specimen) CanTransition(to string) bool {
	switch s.Status {
	case SpecPendingObservation:
		return to == SpecPendingReview || to == SpecSealed
	case SpecPendingReview:
		return to == SpecIdentified || to == SpecInsufficient || to == SpecSealed
	}
	return false
}

// Sealed 返回样本是否已封存。
// 封存后禁止任何直接编辑路径（特征、测量、标注、图像、键版本绑定、
// 样本编辑均须拒绝），以维持证据链不可变这一业务不变量。
func (s *Specimen) Sealed() bool { return s.Status == SpecSealed }

// AddImage 幂等地向样本追加图像哈希（重复哈希合并）。
func (s *Specimen) AddImage(hash string) bool {
	for _, h := range s.ImageHashes {
		if h == hash {
			return false
		}
	}
	s.ImageHashes = append(s.ImageHashes, hash)
	return true
}

// CreateSpecimenInput 是创建样本的入参。
type CreateSpecimenInput struct {
	Researcher  string    `json:"researcher"`
	Station     string    `json:"station"`
	CollectedAt time.Time `json:"collected_at"`
	DepthM      float64   `json:"depth_m"`
	SampleDesc  string    `json:"sample_desc"`
	Images      []string  `json:"images"`
}

// UpdateSpecimenInput 是编辑样本的入参（封存样本禁止编辑）。
type UpdateSpecimenInput struct {
	Station    string `json:"station"`
	SampleDesc string `json:"sample_desc"`
}
