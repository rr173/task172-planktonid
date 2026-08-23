package taxonomy

import "errors"

// 分类模块的领域错误。
var (
	// ErrInvalidKey 表示分类键规则非法（空名、空规则、未知特征类型、区间倒挂）。
	ErrInvalidKey = errors.New("invalid classification key")
)
