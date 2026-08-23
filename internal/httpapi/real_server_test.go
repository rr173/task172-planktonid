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

// TestMixedMeasurementUnitsReportedByAPI verifies the business invariant:
// mixed measurement units on one feature must be reported by the API,
// and the second measurement's magnitude must not be silently corrupted
// (0.045 mm stays 0.045 mm, not rewritten as 0.045 µm).
func TestMixedMeasurementUnitsReportedByAPI(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "units.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	svc := service.New(st)
	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "units key",
		Group: "diatom",
		Rules: []model.KeyRule{{
			Taxon:        "角藻属",
			SupportKinds: []string{"shell"},
			Ranges:       []model.MeasureRange{{Kind: "shell", Min: 20, Max: 80}},
		}},
	})
	if err != nil {
		t.Fatalf("create key: %v", err)
	}
	ts := httptest.NewServer(NewServer(svc).Handler())
	defer ts.Close()

	sp := mustCreateSpecimen(t, ts, key.ID)
	shell := mustAddFeature(t, ts, sp, "shell", key.ID)

	// First measurement: 45 µm, within range → no conflict.
	m1 := mustAddMeasurement(t, ts, shell, 45, "µm")
	if m1.UnitConflict {
		t.Fatalf("first measurement must not be a conflict, got unit_conflict=true")
	}

	// Second measurement in a different unit (mm). Same physical magnitude as
	// 45 µm, but a *different unit spelling* → the API must report the conflict
	// and the feature must be flagged measurement_conflict.
	m2 := mustAddMeasurement(t, ts, shell, 0.045, "mm")
	if !m2.UnitConflict {
		t.Fatal("mixed measurement units must be reported by the API (unit_conflict=true)")
	}
	if m2.Measurement.Unit != "mm" {
		t.Fatalf("mm unit must be preserved as mm, not folded to µm; got %q", m2.Measurement.Unit)
	}
	if m2.Measurement.Value != 0.045 {
		t.Fatalf("0.045 mm must keep its value 0.045 (magnitude not rewritten); got %v", m2.Measurement.Value)
	}

	// The feature itself must reflect the conflict through the public API too.
	feat := mustGetFeature(t, ts, shell)
	if feat.Status != model.FeatMeasurementConflict {
		t.Fatalf("feature must be flagged measurement_conflict, got %q", feat.Status)
	}

	// The specimen-level conflicts endpoint must surface the mixed units.
	reports := mustListConflicts(t, ts, sp)
	if len(reports) != 1 {
		t.Fatalf("expect 1 conflict report, got %d", len(reports))
	}
	if !containsStr(reports[0].Units, "µm") || !containsStr(reports[0].Units, "mm") {
		t.Fatalf("conflict report must list both µm and mm, got %v", reports[0].Units)
	}
}

// --- helpers ---

func mustCreateSpecimen(t *testing.T, ts *httptest.Server, keyID string) string {
	t.Helper()
	payload := `{"researcher":"dr.chen","station":"S01","collected_at":"2026-08-20T08:00:00Z","depth_m":12.5,"sample_desc":"u","images":["sha256:u"]}`
	resp, err := http.Post(ts.URL+"/api/specimens?key_id="+keyID, "application/json", strings.NewReader(payload))
	if err != nil {
		t.Fatalf("POST specimen: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST specimen status: %d", resp.StatusCode)
	}
	var got struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode specimen: %v", err)
	}
	return got.ID
}

func mustAddFeature(t *testing.T, ts *httptest.Server, specimenID, kind, keyID string) string {
	t.Helper()
	body := `{"kind":"` + kind + `","label":"` + kind + `","description":"d"}`
	resp, err := http.Post(ts.URL+"/api/specimens/"+specimenID+"/features?key_id="+keyID, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST feature: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST feature status: %d", resp.StatusCode)
	}
	var got struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode feature: %v", err)
	}
	return got.ID
}

type measurementResp struct {
	Measurement struct {
		Value float64 `json:"value"`
		Unit  string  `json:"unit"`
	} `json:"measurement"`
	UnitConflict bool `json:"unit_conflict"`
}

func mustAddMeasurement(t *testing.T, ts *httptest.Server, featureID string, value float64, unit string) measurementResp {
	t.Helper()
	body := `{"value":` + jsonNumber(value) + `,"unit":"` + unit + `","measurer":"dr.chen"}`
	resp, err := http.Post(ts.URL+"/api/features/"+featureID+"/measurements", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST measurement: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST measurement status: %d", resp.StatusCode)
	}
	var got measurementResp
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode measurement: %v", err)
	}
	return got
}

func mustGetFeature(t *testing.T, ts *httptest.Server, featureID string) struct {
	Status string `json:"status"`
} {
	t.Helper()
	resp, err := http.Get(ts.URL + "/api/features/" + featureID)
	if err != nil {
		t.Fatalf("GET feature: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET feature status: %d", resp.StatusCode)
	}
	var got struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode feature: %v", err)
	}
	return got
}

func mustListConflicts(t *testing.T, ts *httptest.Server, specimenID string) []struct {
	Units []string `json:"units"`
} {
	t.Helper()
	resp, err := http.Get(ts.URL + "/api/specimens/" + specimenID + "/conflicts")
	if err != nil {
		t.Fatalf("GET conflicts: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET conflicts status: %d", resp.StatusCode)
	}
	var got []struct {
		Units []string `json:"units"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode conflicts: %v", err)
	}
	return got
}

func containsStr(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func jsonNumber(f float64) string {
	if f == 0 {
		return "0"
	}
	b, _ := json.Marshal(f)
	return string(b)
}
