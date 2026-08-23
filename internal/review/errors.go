package review

import "errors"

// 复核模块的领域错误。
var (
	// ErrInvalidReview 表示复核意见或裁定参数非法。
	ErrInvalidReview = errors.New("invalid review input")
)
