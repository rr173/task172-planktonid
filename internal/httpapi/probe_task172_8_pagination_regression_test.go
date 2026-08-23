package httpapi

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/service"
    "task172-planktonid/internal/store"
)

func TestBug08PaginationParameters(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := service.New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"page key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell"}}}}); if err != nil { t.Fatal(err) }
    for i := 0; i < 3; i++ { if _, err := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe",Station:"P08",CollectedAt:time.Now().UTC().Add(time.Duration(i)*time.Millisecond),DepthM:float64(i)}, key.ID); err != nil { t.Fatal(err) }; time.Sleep(2*time.Millisecond) }
    ts := httptest.NewServer(NewServer(svc).Handler()); defer ts.Close()
    resp, err := http.Get(ts.URL+"/api/specimens?limit=2&offset=1"); if err != nil { t.Fatal(err) }; defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK { t.Fatalf("status=%d", resp.StatusCode) }
    var body struct { Items []model.Specimen `json:"items"`; Total int `json:"total"` }
    if err := json.NewDecoder(resp.Body).Decode(&body); err != nil { t.Fatal(err) }
    if body.Total != 3 || len(body.Items) != 2 { t.Fatalf("pagination mismatch: total=%d items=%d", body.Total, len(body.Items)) }
}
