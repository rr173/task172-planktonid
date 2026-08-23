package specimen

import "errors"

// 样本模块的输入校验错误。
var (
	// ErrMissingRequired 表示必填字段缺失（研究者、站位、哈希等）。
	ErrMissingRequired = errors.New("required field missing")
)
