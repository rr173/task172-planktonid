package service

import (
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/store"
)

func TestBug06RecoveryQueue(t *testing.T) {
    path := filepath.Join(t.TempDir(), "probe.db")
    st, err := store.Open(path); if err != nil { t.Fatal(err) }
    svc := New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"recovery key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell"}, Ranges:[]model.MeasureRange{{Kind:"shell",Min:20,Max:80}}}}}); if err != nil { t.Fatal(err) }
    sp, err := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe",Station:"P06",CollectedAt:time.Now().UTC(),DepthM:8}, key.ID); if err != nil { t.Fatal(err) }
    f, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind:"shell",Label:"壳体"}, key.ID); if err != nil { t.Fatal(err) }
    if _, _, err := svc.Evidence.AddMeasurement(f.ID, model.AddMeasurementInput{Value:120,Unit:"µm",Measurer:"probe"}); err != nil { t.Fatal(err) }
    cands, _, err := svc.InferRound(sp.ID, key.ID); if err != nil || len(cands) != 1 { t.Fatalf("infer: %v %+v", err, cands) }
    id := cands[0].ID; _ = st.Close()
    st2, err := store.Open(path); if err != nil { t.Fatal(err) }; defer st2.Close()
    report, err := New(st2).Recover(); if err != nil { t.Fatal(err) }
    if len(report.RestoredCandidates) != 1 || report.RestoredCandidates[0] != id { t.Fatalf("recovery queue mismatch: %+v", report) }
}
