package httpapi

import (
	"net/http"
)

// handleInfer POST /api/specimens/{id}/infer?key_id=
func (s *Server) handleInfer(w http.ResponseWriter, r *http.Request) {
	keyID := r.URL.Query().Get("key_id")
	cands, notes, err := s.svc.InferRound(r.PathValue("id"), keyID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeCreated(w, map[string]any{"candidates": cands, "notes": notes, "count": len(cands)})
}

// handleListCandidates GET /api/specimens/{id}/candidates?status=
func (s *Server) handleListCandidates(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	cands, err := s.svc.Store.ListCandidates(r.PathValue("id"), status)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, cands)
}

// handleGetCandidate GET /api/candidates/{id}
func (s *Server) handleGetCandidate(w http.ResponseWriter, r *http.Request) {
	c, err := s.svc.Store.GetCandidate(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, c)
}

// handleLinkEvidence POST /api/candidates/{id}/evidence {feature_id, relation}
func (s *Server) handleLinkEvidence(w http.ResponseWriter, r *http.Request) {
	var in struct {
		FeatureID string `json:"feature_id"`
		Relation  string `json:"relation"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	link, err := s.svc.Evidence.LinkEvidence(r.PathValue("id"), in.FeatureID, in.Relation)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeCreated(w, link)
}

// handleExplainEvidence GET /api/candidates/{id}/evidence
func (s *Server) handleExplainEvidence(w http.ResponseWriter, r *http.Request) {
	ex, err := s.svc.Evidence.Explain(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, ex)
}

// handleConflicts GET /api/specimens/{id}/conflicts
func (s *Server) handleConflicts(w http.ResponseWriter, r *http.Request) {
	reports, err := s.svc.Evidence.Conflicts(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, reports)
}

// handleDraftConclusion POST /api/specimens/{id}/conclusion {candidate_id}
func (s *Server) handleDraftConclusion(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CandidateID string `json:"candidate_id"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	by := r.URL.Query().Get("by")
	cln, err := s.svc.Conclusion.Draft(r.PathValue("id"), in.CandidateID, by)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeCreated(w, cln)
}

// handlePublishConclusion POST /api/conclusions/{id}/publish
func (s *Server) handlePublishConclusion(w http.ResponseWriter, r *http.Request) {
	by := r.URL.Query().Get("by")
	cln, err := s.svc.Conclusion.Publish(r.PathValue("id"), by)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, cln)
}

// handleGetConclusion GET /api/conclusions/{id}
func (s *Server) handleGetConclusion(w http.ResponseWriter, r *http.Request) {
	cln, err := s.svc.Conclusion.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, cln)
}

// handleHistory GET /api/specimens/{id}/history
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	history, err := s.svc.Conclusion.History(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	// 组装时间线：结论轮次 + 审计记录。
	audits, err := s.svc.Store.ListAudit("specimen", r.PathValue("id"), 200)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, map[string]any{"conclusions": history, "audit": audits})
}

// handleListConclusions GET /api/specimens/{id}/conclusions
func (s *Server) handleListConclusions(w http.ResponseWriter, r *http.Request) {
	list, err := s.svc.Conclusion.ListForSpecimen(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, list)
}

// handleStats GET /api/stats
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	st, err := s.svc.Stats()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, st)
}

// handleAudit GET /api/audit/{entityType}/{entityId}
func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	entries, err := s.svc.Store.ListAudit(r.PathValue("entityType"), r.PathValue("entityId"), 200)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, entries)
}
