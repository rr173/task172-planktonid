// Package service 是复核台的编排层：组合样本、分类、证据、复核
// 与结论五个领域模块，对外提供端到端流程与重启恢复能力。
package service

import (
	"task172-planktonid/internal/conclusion"
	"task172-planktonid/internal/evidence"
	"task172-planktonid/internal/model"
	"task172-planktonid/internal/review"
	"task172-planktonid/internal/specimen"
	"task172-planktonid/internal/store"
	"task172-planktonid/internal/taxonomy"
)

// Service 聚合各领域服务，是 httpapi 的唯一依赖。
type Service struct {
	Specimens  *specimen.Service
	Taxonomy   *taxonomy.Service
	Evidence   *evidence.Service
	Review     *review.Service
	Conclusion *conclusion.Service
	Store      *store.Store
}

// New 组装编排服务。
func New(st *store.Store) *Service {
	return &Service{
		Specimens:  specimen.New(st),
		Taxonomy:   taxonomy.New(st),
		Evidence:   evidence.New(st),
		Review:     review.New(st),
		Conclusion: conclusion.New(st),
		Store:      st,
	}
}

// Stats 返回总体统计。
func (s *Service) Stats() (*model.Stats, error) { return s.Store.Stats() }
