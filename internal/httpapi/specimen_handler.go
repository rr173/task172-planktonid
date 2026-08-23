package httpapi

import (
	"net/http"

	"task172-planktonid/internal/model"
)

// handleCreateSpecimen POST /api/specimens
func (s *Server) handleCreateSpecimen(w http.ResponseWriter, r *http.Request) {
	var in model.CreateSpecimenInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	keyID := r.URL.Query().Get("key_id")
	sp, err := s.svc.Specimens.Create(in, keyID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeCreated(w, sp)
}

// handleListSpecimens GET /api/specimens?status=&limit=&offset=
func (s *Server) handleListSpecimens(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	items, total, err := s.svc.Specimens.List(status, parsePage(r))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, map[string]any{"items": items, "total": total})
}

// handleGetSpecimen GET /api/specimens/{id}
func (s *Server) handleGetSpecimen(w http.ResponseWriter, r *http.Request) {
	sp, err := s.svc.Specimens.Get(r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, sp)
}

// handleUpdateSpecimen PATCH /api/specimens/{id}
func (s *Server) handleUpdateSpecimen(w http.ResponseWriter, r *http.Request) {
	var in model.UpdateSpecimenInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	sp, err := s.svc.Specimens.Update(r.PathValue("id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, sp)
}

// handleSealSpecimen POST /api/specimens/{id}/seal
func (s *Server) handleSealSpecimen(w http.ResponseWriter, r *http.Request) {
	by := r.URL.Query().Get("by")
	sp, err := s.svc.Specimens.Seal(r.PathValue("id"), by)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, sp)
}

// handleSubmitReviewSpecimen POST /api/specimens/{id}/submit-review
func (s *Server) handleSubmitReviewSpecimen(w http.ResponseWriter, r *http.Request) {
	by := r.URL.Query().Get("by")
	sp, err := s.svc.Specimens.SubmitForReview(r.PathValue("id"), by)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, sp)
}

// handleAddImage POST /api/specimens/{id}/images
func (s *Server) handleAddImage(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Hash     string `json:"hash"`
		FileName string `json:"file_name"`
		Size     int64  `json:"size_bytes"`
		Uploader string `json:"uploader"`
	}
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	ref, merged, err := s.svc.Specimens.AddImage(r.PathValue("id"), in.Hash, in.FileName, in.Size, in.Uploader)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeCreated(w, map[string]any{"image": ref, "merged": merged})
}
