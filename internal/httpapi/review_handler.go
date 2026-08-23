package httpapi

import (
	"net/http"

	"task172-planktonid/internal/model"
)

// handleSubmitReview POST /api/candidates/{id}/review
func (s *Server) handleSubmitReview(w http.ResponseWriter, r *http.Request) {
	var in model.SubmitReviewInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	opinion, dispute, decided, err := s.svc.Review.SubmitReview(r.PathValue("id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	resp := map[string]any{"opinion": opinion}
	if dispute != nil {
		resp["dispute"] = dispute
		resp["status"] = "dispute_opened"
	} else if decided != nil {
		resp["candidate"] = decided
		resp["status"] = "decided"
	} else {
		resp["status"] = "recorded"
	}
	writeCreated(w, resp)
}

// handleReviewQueue GET /api/review/queue
func (s *Server) handleReviewQueue(w http.ResponseWriter, r *http.Request) {
	queue, err := s.svc.Review.Queue()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, queue)
}

// handleOpinions GET /api/candidates/{id}/opinions
func (s *Server) handleOpinions(w http.ResponseWriter, r *http.Request) {
	ops, err := s.svc.Review.Opinions(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, ops)
}

// handleListDisputes GET /api/disputes?status=
func (s *Server) handleListDisputes(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	items, total, err := s.svc.Review.ListDisputes(status, parsePage(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, map[string]any{"items": items, "total": total})
}

// handleArbitrate POST /api/disputes/{id}/arbitrate
func (s *Server) handleArbitrate(w http.ResponseWriter, r *http.Request) {
	var in model.ArbitrateInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	d, c, err := s.svc.Review.Arbitrate(r.PathValue("id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, map[string]any{"dispute": d, "candidate": c})
}

// handleDismiss POST /api/disputes/{id}/dismiss
func (s *Server) handleDismiss(w http.ResponseWriter, r *http.Request) {
	arbitrator := r.URL.Query().Get("arbitrator")
	note := r.URL.Query().Get("note")
	d, err := s.svc.Review.Dismiss(r.PathValue("id"), arbitrator, note)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, d)
}
