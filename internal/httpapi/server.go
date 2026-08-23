// Package httpapi 提供复核台的 HTTP 层：全部路由以 /api 前缀，
// 覆盖样本、特征、分类键、候选推断、复核、争议、结论发布与历史回溯。
package httpapi

import (
	"net/http"

	"task172-planktonid/internal/service"
)

// Server 持有路由与依赖服务。
type Server struct {
	svc *service.Service
	mux *http.ServeMux
}

// NewServer 创建 HTTP 服务并注册全部路由。
func NewServer(svc *service.Service) *Server {
	s := &Server{svc: svc, mux: http.NewServeMux()}
	s.routes()
	return s
}

// routes 注册所有 /api 路由。
func (s *Server) routes() {
	// 浏览器鉴定复核工作台（根路径）
	s.mux.HandleFunc("GET /", s.handleWorkspace)
	s.mux.HandleFunc("GET /workspace.js", s.handleWorkspaceScript)
	// 样本
	s.mux.HandleFunc("POST /api/specimens", s.handleCreateSpecimen)
	s.mux.HandleFunc("GET /api/specimens", s.handleListSpecimens)
	s.mux.HandleFunc("GET /api/specimens/{id}", s.handleGetSpecimen)
	s.mux.HandleFunc("PATCH /api/specimens/{id}", s.handleUpdateSpecimen)
	s.mux.HandleFunc("POST /api/specimens/{id}/seal", s.handleSealSpecimen)
	s.mux.HandleFunc("POST /api/specimens/{id}/submit-review", s.handleSubmitReviewSpecimen)
	s.mux.HandleFunc("POST /api/specimens/{id}/images", s.handleAddImage)
	// 特征与测量
	s.mux.HandleFunc("POST /api/specimens/{id}/features", s.handleAddFeature)
	s.mux.HandleFunc("GET /api/specimens/{id}/features", s.handleListFeatures)
	s.mux.HandleFunc("GET /api/features/{id}", s.handleGetFeature)
	s.mux.HandleFunc("POST /api/features/{id}/measurements", s.handleAddMeasurement)
	s.mux.HandleFunc("POST /api/features/{id}/annotate", s.handleAnnotateFeature)
	// 分类键
	s.mux.HandleFunc("POST /api/keys", s.handleCreateKey)
	s.mux.HandleFunc("GET /api/keys", s.handleListKeys)
	s.mux.HandleFunc("GET /api/keys/{id}", s.handleGetKey)
	s.mux.HandleFunc("POST /api/keys/{id}/versions", s.handleNewKeyVersion)
	// 推断与候选
	s.mux.HandleFunc("POST /api/specimens/{id}/infer", s.handleInfer)
	s.mux.HandleFunc("GET /api/specimens/{id}/candidates", s.handleListCandidates)
	s.mux.HandleFunc("GET /api/candidates/{id}", s.handleGetCandidate)
	s.mux.HandleFunc("POST /api/candidates/{id}/evidence", s.handleLinkEvidence)
	s.mux.HandleFunc("GET /api/candidates/{id}/evidence", s.handleExplainEvidence)
	s.mux.HandleFunc("GET /api/specimens/{id}/conflicts", s.handleConflicts)
	// 复核与争议
	s.mux.HandleFunc("POST /api/candidates/{id}/review", s.handleSubmitReview)
	s.mux.HandleFunc("GET /api/review/queue", s.handleReviewQueue)
	s.mux.HandleFunc("GET /api/candidates/{id}/opinions", s.handleOpinions)
	s.mux.HandleFunc("GET /api/disputes", s.handleListDisputes)
	s.mux.HandleFunc("POST /api/disputes/{id}/arbitrate", s.handleArbitrate)
	s.mux.HandleFunc("POST /api/disputes/{id}/dismiss", s.handleDismiss)
	// 结论与历史
	s.mux.HandleFunc("POST /api/specimens/{id}/conclusion", s.handleDraftConclusion)
	s.mux.HandleFunc("POST /api/conclusions/{id}/publish", s.handlePublishConclusion)
	s.mux.HandleFunc("GET /api/conclusions/{id}", s.handleGetConclusion)
	s.mux.HandleFunc("GET /api/specimens/{id}/history", s.handleHistory)
	s.mux.HandleFunc("GET /api/specimens/{id}/conclusions", s.handleListConclusions)
	// 统计与审计
	s.mux.HandleFunc("GET /api/stats", s.handleStats)
	s.mux.HandleFunc("GET /api/audit/{entityType}/{entityId}", s.handleAudit)
}

// Handler 返回带中间件的根 handler。
func (s *Server) Handler() http.Handler {
	return withMiddleware(s.mux)
}
