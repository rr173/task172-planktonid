package service

import (
    "errors"
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/store"
)

func TestBug02SealedEdits(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"sealed key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell"}}}}); if err != nil { t.Fatal(err) }
    sp, err := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe", Station:"P02", CollectedAt:time.Now().UTC(), DepthM:8}, key.ID); if err != nil { t.Fatal(err) }
    if _, err := svc.Specimens.Seal(sp.ID, "probe"); err != nil { t.Fatal(err) }
    if _, err := svc.Specimens.Update(sp.ID, model.UpdateSpecimenInput{Station:"changed"}); !errors.Is(err, model.ErrSealed) { t.Fatalf("sealed update error=%v", err) }
    if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind:"shell",Label:"壳体"}, key.ID); !errors.Is(err, model.ErrSealed) { t.Fatalf("sealed feature error=%v", err) }
    if _, _, err := svc.Specimens.AddImage(sp.ID, "sha256:sealed", "", 0, "probe"); !errors.Is(err, model.ErrSealed) { t.Fatalf("sealed image error=%v", err) }
}
