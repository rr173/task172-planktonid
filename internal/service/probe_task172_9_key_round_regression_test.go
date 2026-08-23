package service

import (
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/store"
)

func TestBug09KeyRoundBinding(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"round key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"甲属", SupportKinds:[]string{"shell"}}}}); if err != nil { t.Fatal(err) }
    sp, err := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe",Station:"P09",CollectedAt:time.Now().UTC(),DepthM:8}, key.ID); if err != nil { t.Fatal(err) }
    newKey, _, err := svc.NewKeyRound(sp.ID, key.ID, model.CreateKeyVersionInput{Name:"round v2", Rules:[]model.KeyRule{{Taxon:"乙属", SupportKinds:[]string{"shell"}}}}); if err != nil { t.Fatal(err) }
    got, err := svc.Specimens.Get(sp.ID); if err != nil { t.Fatal(err) }
    if got.KeyVersion != newKey.Version || got.Status != model.SpecPendingObservation { t.Fatalf("round binding mismatch: got version=%d status=%s want=%d", got.KeyVersion, got.Status, newKey.Version) }
}
