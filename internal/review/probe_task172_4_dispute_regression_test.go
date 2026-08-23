package review_test

import (
    "path/filepath"
    "testing"
    "time"
    "task172-planktonid/internal/model"
    "task172-planktonid/internal/service"
    "task172-planktonid/internal/store"
)

func TestBug04OppositeReviewsOpenDispute(t *testing.T) {
    st, err := store.Open(filepath.Join(t.TempDir(), "probe.db")); if err != nil { t.Fatal(err) }
    defer st.Close(); svc := service.New(st)
    key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{Name:"review key", Group:"probe", Rules:[]model.KeyRule{{Taxon:"角藻属", SupportKinds:[]string{"shell","spine"}}}}); if err != nil { t.Fatal(err) }
    sp, err := svc.Specimens.Create(model.CreateSpecimenInput{Researcher:"probe",Station:"P04",CollectedAt:time.Now().UTC(),DepthM:8}, key.ID); if err != nil { t.Fatal(err) }
    for _, kind := range []string{"shell","spine"} { if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{Kind:kind,Label:kind}, key.ID); err != nil { t.Fatal(err) } }
    cands, _, err := svc.InferRound(sp.ID, key.ID); if err != nil || len(cands) != 1 { t.Fatalf("infer: %v %+v", err, cands) }
    if _, _, _, err := svc.Review.SubmitReview(cands[0].ID, model.SubmitReviewInput{Verdict:"confirm",By:"a"}); err != nil { t.Fatal(err) }
    _, dispute, _, err := svc.Review.SubmitReview(cands[0].ID, model.SubmitReviewInput{Verdict:"reject",By:"b"})
    if err != nil { t.Fatal(err) }
    if dispute == nil || dispute.Status != model.DisputeOpen { t.Fatalf("opposite reviews did not open dispute: %+v", dispute) }
}
