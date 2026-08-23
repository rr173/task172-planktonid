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

// NormalizeUnit 将常见单位同义化（仅折叠拼写，不改变量级），
// 用于识别测量单位冲突。
//
// 注意：mm/cm/nm 与 µm 是不同量级的单位，这里必须保持各自的
// 规范拼写，AddMeasurement 才能把"同一特征上混用 mm 与 µm"
// 判定为单位冲突并报告。数值在不同单位间的换算由
// taxonomy.ToMicron 在比较测量范围时统一完成，切勿在此把
// mm 折叠为 µm：那会把 0.045 mm 静默改写成 0.045 µm，
// 既损坏数值证据，又掩盖了本应被报告的单位冲突。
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
