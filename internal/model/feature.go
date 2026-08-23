package model

import "time"

// FeatureKind 形态特征类型：壳体、棘刺、细胞群、鞭毛、色素体等。
type FeatureKind string

// 预置特征类型（分类键必须覆盖这些类型之一，标注未知类型会被拒绝）。
const (
	KindShell      FeatureKind = "shell"      // 壳体
	KindSpine      FeatureKind = "spine"      // 棘刺
	KindColony     FeatureKind = "colony"     // 细胞群
	KindFlagellum  FeatureKind = "flagellum"  // 鞭毛
	KindPlastid    FeatureKind = "plastid"    // 色素体
	KindTheca      FeatureKind = "theca"      // 壳壁纹饰
)

// ValidFeatureKind 判断特征类型是否在允许集合内。
func ValidFeatureKind(k string) bool {
	switch FeatureKind(k) {
	case KindShell, KindSpine, KindColony, KindFlagellum, KindPlastid, KindTheca:
		return true
	}
	return false
}

// MorphologicalFeature 记录样本上的一次形态观察。
// 状态：unannotated(未标注) -> supporting(支持) | excluding(排除) | measurement_conflict(测量冲突)
type MorphologicalFeature struct {
	ID          string    `json:"id"`
	SpecimenID  string    `json:"specimen_id"`
	Kind        string    `json:"kind"`
	Label       string    `json:"label"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	Measurements []Measurement `json:"measurements"`
	Annotator   string    `json:"annotator,omitempty"`
	AnnotatedAt *time.Time `json:"annotated_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
}

// 特征状态常量。
const (
	FeatUnannotated        = "unannotated"
	FeatSupporting         = "supporting"
	FeatExcluding          = "excluding"
	FeatMeasurementConflict = "measurement_conflict"
)

// Measurement 是单个形态测量值，携带单位（默认微米 µm）。
type Measurement struct {
	ID        string    `json:"id"`
	FeatureID string    `json:"feature_id"`
	Value     float64   `json:"value"`
	Unit      string    `json:"unit"`
	Measurer  string    `json:"measurer"`
	At        time.Time `json:"at"`
}

// NormalizeUnit 将常见单位同义化，识别单位冲突。
//
// 仅归并微米的同义写法（um/micron/μm → µm）。毫米/厘米/纳米保持
// 原单位：把 "mm" 改写成 "µm" 却不换算数值，会让 1 mm 的测量被当作
// 1 µm 存储，违反"毫米测量必须遵循微米范围"的不变量——真实换算
// 应在比较阶段经 taxonomy.ToMicron 完成，存储时只做单位归并不做量级缩放。
func NormalizeUnit(u string) string {
	switch u {
	case "µm", "um", "micron", "microns", "μm":
		return "µm"
	case "mm", "millimeter", "millimeters":
		return "mm"
	case "cm", "centimeter", "centimeters":
		return "cm"
	case "nm", "nanometer", "nanometers":
		return "nm"
	}
	return u
}

// CreateFeatureInput 是创建形态特征的入参。
type CreateFeatureInput struct {
	Kind        string  `json:"kind"`
	Label       string  `json:"label"`
	Description string  `json:"description"`
}

// AddMeasurementInput 是追加测量值的入参。
type AddMeasurementInput struct {
	Value    float64 `json:"value"`
	Unit     string  `json:"unit"`
	Measurer string  `json:"measurer"`
}

// AnnotateInput 是对特征做支持/排除标注的入参。
type AnnotateInput struct {
	Status string `json:"status"`
	By     string `json:"by"`
	Note   string `json:"note,omitempty"`
}
