package evidence

import "errors"

// 证据模块的领域错误。
var (
	// ErrInvalidAnnotation 表示标注状态或证据关系非法。
	ErrInvalidAnnotation = errors.New("invalid annotation or relation")
)
