package model

import "errors"

// 领域错误：错误边界统一由领域包抛出，httpapi 层映射为 HTTP 状态码。
var (
	// ErrNotFound 表示目标实体不存在。
	ErrNotFound = errors.New("entity not found")
	// ErrConflict 表示唯一约束或状态冲突（并发写、重复图像哈希合并等）。
	ErrConflict = errors.New("state conflict")
	// ErrInvalidState 表示状态机不允许的流转。
	ErrInvalidState = errors.New("invalid state transition")
	// ErrSealed 表示样本已封存，禁止直接编辑。
	ErrSealed = errors.New("specimen is sealed")
	// ErrCrossReference 表示证据引用了其它样本的特征（跨样本证据引用被禁止）。
	ErrCrossReference = errors.New("cross-sample evidence reference is forbidden")
	// ErrUnknownFeature 表示特征类型不在当前分类键中。
	ErrUnknownFeature = errors.New("feature type not present in classification key")
	// ErrUnitConflict 表示同一样本内测量单位不一致。
	ErrUnitConflict = errors.New("measurement unit conflict")
	// ErrDisputeExists 表示该候选已有未决争议，禁止再次提交对立意见。
	ErrDisputeExists = errors.New("open dispute already exists for candidate")
	// ErrInsufficient 表示证据不足以形成结论。
	ErrInsufficient = errors.New("insufficient evidence for conclusion")
)
