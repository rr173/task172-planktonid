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

func TestBug10UnitConflictAPI(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := service.New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"unit key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell"}}}}); if err != nil { t.Fatal(err) }
    sp, err := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe",Station:"P10",CollectedAt:time.Now().UTC(),DepthM:8}, key.ID); if err != nil { t.Fatal(err) }
    ts := httptest.NewServer(NewServer(svc).Handler()); defer ts.Close()
    req, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/specimens/"+sp.ID+"/features?key_id="+key.ID, strings.NewReader(`{"kind":"shell","label":"壳体"}`)); req.Header.Set("Content-Type","application/json")
    resp, err := http.DefaultClient.Do(req); if err != nil { t.Fatal(err) }
    var feature struct { ID string `json:"id"` }; _ = json.NewDecoder(resp.Body).Decode(&feature); resp.Body.Close(); if resp.StatusCode != http.StatusCreated { t.Fatalf("feature status=%d", resp.StatusCode) }
    post := func(unit string) bool { r, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/features/"+feature.ID+"/measurements", strings.NewReader(`{"value":1,"unit":"`+unit+`","measurer":"probe"}`)); r.Header.Set("Content-Type","application/json"); x, e := http.DefaultClient.Do(r); if e != nil { t.Fatal(e) }; defer x.Body.Close(); var body struct { UnitConflict bool `json:"unit_conflict"` }; _ = json.NewDecoder(x.Body).Decode(&body); return body.UnitConflict }
    if post("µm") { t.Fatal("first measurement unexpectedly conflicted") }
    if !post("millimeter") { t.Fatal("unit conflict was not reported") }
}
