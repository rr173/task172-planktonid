package conclusion_test

import (
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/service"
    "task172-planktonid/internal/store"
)

func TestBug05SnapshotFreeze(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := service.New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"snapshot key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell"}}}}); if err != nil { t.Fatal(err) }
    sp, err := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe",Station:"P05",CollectedAt:time.Now().UTC(),DepthM:8}, key.ID); if err != nil { t.Fatal(err) }
    if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind:"shell",Label:"壳体"}, key.ID); err != nil { t.Fatal(err) }
    cands, _, err := svc.InferRound(sp.ID, key.ID); if err != nil { t.Fatal(err) }
    if _, err := st.SetCandidateStatus(cands[0].ID, model.CandConfirmed, "probe", "confirmed"); err != nil { t.Fatal(err) }
    cln, err := svc.Conclusion.Draft(sp.ID, cands[0].ID, "probe"); if err != nil { t.Fatal(err) }
    if _, err := svc.Conclusion.Publish(cln.ID, "probe"); err != nil { t.Fatal(err) }
    got, err := svc.Conclusion.Get(cln.ID); if err != nil { t.Fatal(err) }
    if got.Snapshot.FeatureCount != 1 || got.Snapshot.KeyVersion != 1 { t.Fatalf("snapshot changed during publish: %+v", got.Snapshot) }
}
