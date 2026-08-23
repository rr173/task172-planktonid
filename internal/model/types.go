// Package model 定义浮游生物形态鉴定证据复核台的核心领域实体、
// 状态枚举与领域错误。所有实体均带有稳定标识与审计时间戳，
// 供 store 层映射到 SQLite 持久化。
package model

import "time"

// ID 生成约定：样本/特征/候选/结论等使用形如
// "spc-xxxxxxxx"、"fea-xxxxxxxx" 的前缀标识，避免跨表主键歧义。

// NewID 由调用方按前缀拼装，本包只提供时间戳常量。

// TimeNow 返回当前时间（UTC），统一由领域层使用，便于测试注入。
var TimeNow = func() time.Time { return time.Now().UTC() }

// Page 是列表查询的分页参数。
type Page struct {
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// Normalize 将非法分页值收敛为安全默认值。
func (p Page) Normalize() Page {
	if p.Limit <= 0 || p.Limit >= 200 {
		p.Limit = 50
	}
	if p.Offset < 0 {
		p.Offset = 0
	}
	return p
}

// StatusRow 是状态机流转记录，追加进各实体审计历史。
type StatusRow struct {
	From  string    `json:"from"`
	To    string    `json:"to"`
	At    time.Time `json:"at"`
	By    string    `json:"by"`
	Note  string    `json:"note,omitempty"`
}
