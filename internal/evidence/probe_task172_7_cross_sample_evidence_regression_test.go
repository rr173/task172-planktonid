package evidence_test

import (
    "errors"
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/service"
    "task172-planktonid/internal/store"
)

func TestBug07CrossSampleEvidenceRejected(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := service.New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"evidence key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell"}}}}); if err != nil { t.Fatal(err) }
    makeSpecimen := func(station string) *model.Specimen { sp, e := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe",Station:station,CollectedAt:time.Now().UTC(),DepthM:8}, key.ID); if e != nil { t.Fatal(e) }; return sp }
    first, second := makeSpecimen("P07A"), makeSpecimen("P07B")
    f, err := svc.Evidence.AddFeature(first.ID, model.CreateFeatureInput{Kind:"shell",Label:"壳体"}, key.ID); if err != nil { t.Fatal(err) }
    if _, err := svc.Evidence.AddFeature(second.ID, model.CreateFeatureInput{Kind:"shell",Label:"壳体"}, key.ID); err != nil { t.Fatal(err) }
    cands, _, err := svc.InferRound(second.ID, key.ID); if err != nil { t.Fatal(err) }
    if _, err := svc.Evidence.LinkEvidence(cands[0].ID, f.ID, model.RelSupporting); !errors.Is(err, model.ErrCrossReference) { t.Fatalf("cross-sample link error=%v", err) }
}
