package httpapi

import (
	"net/http"

	"task172-planktonid/internal/model"
	"task172-planktonid/internal/taxonomy"
)

// handleCreateKey POST /api/keys
func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	var in model.CreateKeyInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	if err := taxonomy.ValidateKey(in.Rules); err != nil {
		writeErr(w, err)
		return
	}
	k, err := s.svc.Taxonomy.CreateKey(in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeCreated(w, k)
}

// handleListKeys GET /api/keys
func (s *Server) handleListKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := s.svc.Taxonomy.ListKeys()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, keys)
}

// handleGetKey GET /api/keys/{id}?version=
func (s *Server) handleGetKey(w http.ResponseWriter, r *http.Request) {
	version := atoi(r.URL.Query().Get("version"))
	k, err := s.svc.Taxonomy.GetKey(r.PathValue("id"), version)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeOK(w, k)
}

// handleNewKeyVersion POST /api/keys/{id}/versions
func (s *Server) handleNewKeyVersion(w http.ResponseWriter, r *http.Request) {
	var in model.CreateKeyVersionInput
	if err := decode(r, &in); err != nil {
		writeErr(w, errBadBody())
		return
	}
	if err := taxonomy.ValidateKey(in.Rules); err != nil {
		writeErr(w, err)
		return
	}
	k, err := s.svc.Taxonomy.NewVersion(r.PathValue("id"), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeCreated(w, k)
}
