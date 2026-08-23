package service

import (
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/store"
)

func TestBug03ImageDedupe(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"image key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell"}}}}); if err != nil { t.Fatal(err) }
    makeSpecimen := func(station string) *model.Specimen { sp, e := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe",Station:station,CollectedAt:time.Now().UTC(),DepthM:8}, key.ID); if e != nil { t.Fatal(e) }; return sp }
    first, second := makeSpecimen("P03A"), makeSpecimen("P03B")
    if _, merged, err := svc.Specimens.AddImage(first.ID, "sha256:same", "a.png", 1, "probe"); err != nil || merged { t.Fatalf("first image: merged=%v err=%v", merged, err) }
    ref, merged, err := svc.Specimens.AddImage(second.ID, "sha256:same", "b.png", 2, "probe")
    if err != nil || !merged || ref.SpecimenID != first.ID { t.Fatalf("duplicate image was not merged: ref=%+v merged=%v err=%v", ref, merged, err) }
}
