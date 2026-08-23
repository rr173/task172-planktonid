package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"task172-planktonid/internal/model"
	"task172-planktonid/internal/service"
	"task172-planktonid/internal/store"
)

// TestRealServerSpecimenRoundTrip exercises the public HTTP entry point with
// an actual httptest server and verifies that a created specimen is returned
// by both the collection and detail endpoints.
func TestRealServerSpecimenRoundTrip(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "roundtrip.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	svc := service.New(st)
	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "roundtrip key",
		Group: "diatom",
		Rules: []model.KeyRule{{Taxon: "角藻属", SupportKinds: []string{"shell"}}},
	})
	if err != nil {
		t.Fatalf("create classification key: %v", err)
	}
	ts := httptest.NewServer(NewServer(svc).Handler())
	defer ts.Close()

	payload := `{"researcher":"dr.chen","station":"S01","collected_at":"2026-08-20T08:00:00Z","depth_m":12.5,"sample_desc":"近岸表层水样","images":["sha256:roundtrip"]}`
	resp, err := http.Post(ts.URL+"/api/specimens?key_id="+key.ID, "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("POST specimen: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		resp.Body.Close()
		t.Fatalf("POST specimen status: %d", resp.StatusCode)
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		resp.Body.Close()
		t.Fatalf("decode created specimen: %v", err)
	}
	resp.Body.Close()
	if created.ID == "" {
		t.Fatal("created specimen has empty id")
	}

	listResp, err := http.Get(ts.URL + "/api/specimens?limit=10")
	if err != nil {
		t.Fatalf("GET specimens: %v", err)
	}
	defer listResp.Body.Close()
	if listResp.StatusCode != http.StatusOK {
		t.Fatalf("GET specimens status: %d", listResp.StatusCode)
	}
	var listed struct {
		Items []struct {
			ID          string    `json:"id"`
			CollectedAt time.Time `json:"collected_at"`
		} `json:"items"`
		Total int `json:"total"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&listed); err != nil {
		t.Fatalf("decode specimen list: %v", err)
	}
	if listed.Total != 1 || len(listed.Items) != 1 || listed.Items[0].ID != created.ID {
		t.Fatalf("unexpected specimen list: %+v", listed)
	}
	if listed.Items[0].CollectedAt.IsZero() {
		t.Fatal("collected_at was not persisted through HTTP")
	}

	detailResp, err := http.Get(ts.URL + "/api/specimens/" + created.ID)
	if err != nil {
		t.Fatalf("GET specimen detail: %v", err)
	}
	defer detailResp.Body.Close()
	if detailResp.StatusCode != http.StatusOK {
		t.Fatalf("GET specimen detail status: %d", detailResp.StatusCode)
	}
	var detail struct {
		ID          string   `json:"id"`
		ImageHashes []string `json:"image_hashes"`
	}
	if err := json.NewDecoder(detailResp.Body).Decode(&detail); err != nil {
		t.Fatalf("decode specimen detail: %v", err)
	}
	if detail.ID != created.ID || len(detail.ImageHashes) != 1 || detail.ImageHashes[0] != "sha256:roundtrip" {
		t.Fatalf("unexpected specimen detail: %+v", detail)
	}
}

// TestPaginationPreservesLimitAndOffset verifies the pagination invariant:
// HTTP limit/offset query parameters must actually constrain the returned
// result set (items reflect the requested window while total reflects the
// full count). This guards against both the param-name drift (limit vs
// page_size) and the LIMIT/OFFSET argument-order swap regressions.
func TestPaginationPreservesLimitAndOffset(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "paging.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	svc := service.New(st)
	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "paging key",
		Group: "diatom",
		Rules: []model.KeyRule{{Taxon: "角藻属", SupportKinds: []string{"shell"}}},
	})
	if err != nil {
		t.Fatalf("create classification key: %v", err)
	}
	ts := httptest.NewServer(NewServer(svc).Handler())
	defer ts.Close()

	const n = 3
	var ids []string
	for i := 0; i < n; i++ {
		payload := `{"researcher":"dr.chen","station":"S01","collected_at":"2026-08-20T08:00:00Z","depth_m":12.5,"sample_desc":"近岸表层水样","images":["sha256:p` + string(rune('0'+i)) + `"]}`
		resp, err := http.Post(ts.URL+"/api/specimens?key_id="+key.ID, "application/json", strings.NewReader(payload))
		if err != nil {
			t.Fatalf("POST specimen %d: %v", i, err)
		}
		var c struct{ ID string `json:"id"` }
		if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
			resp.Body.Close()
			t.Fatalf("decode created specimen %d: %v", i, err)
		}
		resp.Body.Close()
		ids = append(ids, c.ID)
	}

	page2, err := http.Get(ts.URL + "/api/specimens?limit=1&offset=1")
	if err != nil {
		t.Fatalf("GET specimens page2: %v", err)
	}
	defer page2.Body.Close()
	var mid struct {
		Items []struct{ ID string `json:"id"` } `json:"items"`
		Total int                            `json:"total"`
	}
	if err := json.NewDecoder(page2.Body).Decode(&mid); err != nil {
		t.Fatalf("decode page2: %v", err)
	}
	if mid.Total != n {
		t.Fatalf("total: want %d, got %d (limit/offset must not erode the full count)", n, mid.Total)
	}
	if len(mid.Items) != 1 {
		t.Fatalf("limit must constrain the window: want 1 item, got %d", len(mid.Items))
	}
	if mid.Items[0].ID == "" {
		t.Fatal("limit=1&offset=1 returned an empty row where the second specimen should be")
	}

	// offset=0&limit=1 yields the newest specimen (ORDER BY created_at DESC);
	// offset=1&limit=1 yields the second-newest. The two windows must differ.
	page1, err := http.Get(ts.URL + "/api/specimens?limit=1&offset=0")
	if err != nil {
		t.Fatalf("GET specimens page1: %v", err)
	}
	var first struct {
		Items []struct{ ID string `json:"id"` } `json:"items"`
	}
	if err := json.NewDecoder(page1.Body).Decode(&first); err != nil {
		page1.Body.Close()
		t.Fatalf("decode page1: %v", err)
	}
	page1.Body.Close()
	if len(first.Items) != 1 || first.Items[0].ID == mid.Items[0].ID {
		t.Fatalf("offset must advance the window: first=%+v mid=%+v", first, mid)
	}
	_ = ids
}
