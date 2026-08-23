package httpapi

import (
	"errors"
	"net/http"

	"task172-planktonid/internal/model"
)

// handleAddFeature POST /api/specimens/{id}/features
func (s *Server) handleAddFeature(w http.ResponseWriter, r *http.Request) {
	var in model.CreateFeatureInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	keyID := r.URL.Query().Get("key_id")
	f, err := s.svc.Evidence.AddFeature(r.PathValue("id"), in, keyID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeCreated(w, f)
}

// handleListFeatures GET /api/specimens/{id}/features
func (s *Server) handleListFeatures(w http.ResponseWriter, r *http.Request) {
	feats, err := s.svc.Evidence.ListFeatures(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, feats)
}

// handleGetFeature GET /api/features/{id}
func (s *Server) handleGetFeature(w http.ResponseWriter, r *http.Request) {
	f, err := s.svc.Store.GetFeature(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, f)
}

// handleAddMeasurement POST /api/features/{id}/measurements
func (s *Server) handleAddMeasurement(w http.ResponseWriter, r *http.Request) {
	var in model.AddMeasurementInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	m, conflict, err := s.svc.Evidence.AddMeasurement(r.PathValue("id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	// 混合测量单位必须由 API 报告：返回 AddMeasurement 的真实冲突判定，
	// 而不是常量 false，否则特征已标记 measurement_conflict 而前端无感。
	writeCreated(w, map[string]any{"measurement": m, "unit_conflict": conflict})
}

// handleAnnotateFeature POST /api/features/{id}/annotate
func (s *Server) handleAnnotateFeature(w http.ResponseWriter, r *http.Request) {
	var in model.AnnotateInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	f, err := s.svc.Evidence.Annotate(r.PathValue("id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, f)
}

// errBadBody 返回请求体解析失败错误。
func errBadBody() error { return errors.New("invalid request body") }
