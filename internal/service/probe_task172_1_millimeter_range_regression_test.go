package service

import (
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/store"
)

func TestBug01MillimeterRange(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"mm key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell","spine"}, Ranges:[]model.MeasureRange{{Kind:"shell",Min:20,Max:80}}}}}); if err != nil { t.Fatal(err) }
    sp, err := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe", Station:"P01", CollectedAt:time.Now().UTC(), DepthM:8}, key.ID); if err != nil { t.Fatal(err) }
    shell, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind:"shell",Label:"壳体"}, key.ID); if err != nil { t.Fatal(err) }
    if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind:"spine",Label:"棘刺"}, key.ID); err != nil { t.Fatal(err) }
    if _, _, err := svc.Evidence.AddMeasurement(shell.ID, model.AddMeasurementInput{Value:.045,Unit:"millimeter",Measurer:"probe"}); err != nil { t.Fatal(err) }
    cands, _, err := svc.InferRound(sp.ID, key.ID); if err != nil { t.Fatal(err) }
    if len(cands) != 1 || cands[0].Status != model.CandPlausible { t.Fatalf("millimeter range was not normalized: %+v", cands) }
}
