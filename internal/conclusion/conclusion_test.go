package conclusion_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"task172-planktonid/internal/model"
	"task172-planktonid/internal/service"
	"task172-planktonid/internal/store"
)

// setup 构建一个可发布结论的最小场景：键 v1 + 样本 + 两条支持特征 +
// 推断（候选 plausible）+ 一致 confirm 意见推进为 confirmed + 提交复核。
// 返回编排服务、样本 ID、键 ID 与候选 ID。
func setup(t *testing.T) (*service.Service, *model.Specimen, *model.ClassificationKey, *model.TaxonCandidate) {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "conclusion.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	svc := service.New(st)

	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "结论快照键",
		Group: "硅藻",
		Rules: []model.KeyRule{
			{
				Taxon:        "角藻属",
				SupportKinds: []string{"shell", "spine"},
				ExcludeKinds: []string{"colony"},
				Ranges:       []model.MeasureRange{{Kind: "shell", Min: 20, Max: 80}},
			},
		},
	})
	if err != nil {
		t.Fatalf("create key: %v", err)
	}
	sp, err := svc.Specimens.Create(model.CreateSpecimenInput{
		Researcher:  "dr.chen",
		Station:     "S01",
		CollectedAt: time.Now().Add(-time.Hour),
		DepthM:      10,
	}, key.ID)
	if err != nil {
		t.Fatalf("create specimen: %v", err)
	}
	shell, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{
		Kind: "shell", Label: "壳体", Description: "硅质壳体",
	}, key.ID)
	if err != nil {
		t.Fatalf("add shell: %v", err)
	}
	if _, _, err := svc.Evidence.AddMeasurement(shell.ID, model.AddMeasurementInput{
		Value: 45, Unit: "µm", Measurer: "dr.chen",
	}); err != nil {
		t.Fatalf("measure shell: %v", err)
	}
	if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{
		Kind: "spine", Label: "棘刺",
	}, key.ID); err != nil {
		t.Fatalf("add spine: %v", err)
	}
	cands, _, err := svc.InferRound(sp.ID, key.ID)
	if err != nil || len(cands) != 1 {
		t.Fatalf("infer: %v / %d", err, len(cands))
	}
	c := cands[0]
	if c.Status != model.CandPlausible {
		t.Fatalf("expect plausible, got %s", c.Status)
	}
	// 两条一致 confirm 意见把候选推进为 confirmed（满足 Draft 前置）。
	if _, _, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{
		Verdict: "confirm", Reason: "形态符合", By: "rev1",
	}); err != nil {
		t.Fatalf("review1: %v", err)
	}
	if _, _, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{
		Verdict: "confirm", Reason: "形态符合", By: "rev2",
	}); err != nil {
		t.Fatalf("review2: %v", err)
	}
	if _, err := svc.Specimens.SubmitForReview(sp.ID, "dr.chen"); err != nil {
		t.Fatalf("submit for review: %v", err)
	}
	decided, err := svc.Store.GetCandidate(c.ID)
	if err != nil {
		t.Fatalf("get decided candidate: %v", err)
	}
	return svc, sp, key, decided
}

// TestPublishFreezesSnapshot 验证发布即冻结证据快照不变量：
//   - 发布后快照真实落盘（FeatureCount/Candidates/Opinions/KeyVersion 非空）；
//   - 快照键版本等于结论绑定的键版本（不是 +1 的错误值）；
//   - 关闭重开数据库后快照完整可读（持久化）；
//   - 发布新键版本后，历史已发布结论的快照保持原值不被篡改。
func TestPublishFreezesSnapshot(t *testing.T) {
	svc, sp, key, decided := setup(t)

	cln, err := svc.Conclusion.Draft(sp.ID, decided.ID, "dr.chen")
	if err != nil {
		t.Fatalf("draft: %v", err)
	}
	pub, err := svc.Conclusion.Publish(cln.ID, "dr.chen")
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if pub.Status != model.ConcPublished {
		t.Fatalf("expect published, got %s", pub.Status)
	}
	if pub.Snapshot.FeatureCount != 2 {
		t.Fatalf("snapshot feature count: want 2, got %d", pub.Snapshot.FeatureCount)
	}
	if len(pub.Snapshot.Candidates) != 1 {
		t.Fatalf("snapshot candidates: want 1, got %d", len(pub.Snapshot.Candidates))
	}
	if len(pub.Snapshot.Opinions) != 2 {
		t.Fatalf("snapshot opinions: want 2, got %d", len(pub.Snapshot.Opinions))
	}
	if pub.Snapshot.KeyVersion != cln.KeyVersion {
		t.Fatalf("snapshot key version: want %d (conclusion-bound), got %d",
			cln.KeyVersion, pub.Snapshot.KeyVersion)
	}
	freezeRev := pub.Snapshot.SpecimenRev
	freezeKey := pub.Snapshot.KeyVersion

	// 重新读取必须与发布时一致：快照已冻结落盘。
	reread, err := svc.Conclusion.Get(cln.ID)
	if err != nil {
		t.Fatalf("reread conclusion: %v", err)
	}
	if reread.Snapshot.SpecimenRev != freezeRev || reread.Snapshot.KeyVersion != freezeKey {
		t.Fatalf("snapshot not frozen on reread: rev=%d/%d key=%d/%d",
			reread.Snapshot.SpecimenRev, freezeRev, reread.Snapshot.KeyVersion, freezeKey)
	}
	if reread.Snapshot.FeatureCount != 2 {
		t.Fatalf("reread snapshot feature count: want 2, got %d", reread.Snapshot.FeatureCount)
	}

	// 发布新键版本 + 新推断轮次：旧轮次已发布结论被标记 superseded，
	// 但其冻结快照必须保持原值不变（历史回溯仍读到原始证据）。
	if _, _, err := svc.NewKeyRound(sp.ID, key.ID, model.CreateKeyVersionInput{
		Name: "结论快照键 v2",
		Rules: []model.KeyRule{
			{
				Taxon:        "角藻属",
				SupportKinds: []string{"shell", "spine"},
				Ranges:       []model.MeasureRange{{Kind: "shell", Min: 15, Max: 60}},
			},
		},
	}); err != nil {
		t.Fatalf("new key round: %v", err)
	}
	// 新轮次启动后没有新的已发布结论：旧结论已被 superseded。
	if hist, err := svc.Conclusion.LatestPublished(sp.ID); err != nil {
		t.Fatalf("latest published lookup: %v", err)
	} else if hist != nil {
		t.Fatalf("superseded conclusion must not remain latest_published, got %s", hist.ID)
	}
	// 历史时间线仍可读到原已发布结论，且其快照未被篡改。
	all, err := svc.Conclusion.History(sp.ID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	var frozen *model.Conclusion
	for _, c := range all {
		if c.ID == pub.ID {
			frozen = c
		}
	}
	if frozen == nil {
		t.Fatalf("published conclusion %s missing from history", pub.ID)
	}
	if frozen.Status != model.ConcSuperseded {
		t.Fatalf("superseded conclusion status: want %s, got %s", model.ConcSuperseded, frozen.Status)
	}
	if frozen.Snapshot.SpecimenRev != freezeRev || frozen.Snapshot.KeyVersion != freezeKey {
		t.Fatalf("frozen snapshot mutated after key round: rev=%d/%d key=%d/%d",
			frozen.Snapshot.SpecimenRev, freezeRev, frozen.Snapshot.KeyVersion, freezeKey)
	}
	if frozen.Snapshot.FeatureCount != 2 || len(frozen.Snapshot.Opinions) != 2 {
		t.Fatalf("frozen snapshot content mutated: features=%d opinions=%d",
			frozen.Snapshot.FeatureCount, len(frozen.Snapshot.Opinions))
	}
}

// TestSnapshotSurvivesReopen 验证发布快照经关闭重开数据库后完整恢复。
func TestSnapshotSurvivesReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "reopen-conclusion.db")
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(st)
	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "重开键",
		Group: "测试",
		Rules: []model.KeyRule{{Taxon: "角藻属", SupportKinds: []string{"shell", "spine"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	sp, err := svc.Specimens.Create(model.CreateSpecimenInput{
		Researcher:  "dr.chen",
		Station:     "S01",
		CollectedAt: time.Now().Add(-time.Hour),
		DepthM:      10,
	}, key.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{
		Kind: "shell", Label: "壳体",
	}, key.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{
		Kind: "spine", Label: "棘刺",
	}, key.ID); err != nil {
		t.Fatal(err)
	}
	cands, _, err := svc.InferRound(sp.ID, key.ID)
	if err != nil || len(cands) != 1 {
		t.Fatalf("infer: %v / %d", err, len(cands))
	}
	c := cands[0]
	if _, _, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{Verdict: "confirm", By: "rev1"}); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := svc.Review.SubmitReview(c.ID, model.SubmitReviewInput{Verdict: "confirm", By: "rev2"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Specimens.SubmitForReview(sp.ID, "dr.chen"); err != nil {
		t.Fatal(err)
	}
	decided, _ := svc.Store.GetCandidate(c.ID)
	cln, err := svc.Conclusion.Draft(sp.ID, decided.ID, "dr.chen")
	if err != nil {
		t.Fatal(err)
	}
	pub, err := svc.Conclusion.Publish(cln.ID, "dr.chen")
	if err != nil {
		t.Fatal(err)
	}
	wantFeatures := pub.Snapshot.FeatureCount
	wantKey := pub.Snapshot.KeyVersion
	wantRev := pub.Snapshot.SpecimenRev

	st.Close()
	st2, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	svc2 := service.New(st2)
	got, err := svc2.Conclusion.Get(pub.ID)
	if err != nil {
		t.Fatalf("reopen get conclusion: %v", err)
	}
	if got.Snapshot.FeatureCount != wantFeatures || got.Snapshot.KeyVersion != wantKey || got.Snapshot.SpecimenRev != wantRev {
		t.Fatalf("snapshot not restored after reopen: features=%d/%d key=%d/%d rev=%d/%d",
			got.Snapshot.FeatureCount, wantFeatures, got.Snapshot.KeyVersion, wantKey, got.Snapshot.SpecimenRev, wantRev)
	}
	if len(got.Snapshot.Candidates) == 0 || len(got.Snapshot.Opinions) == 0 {
		t.Fatalf("snapshot candidates/opinions empty after reopen: %d/%d",
			len(got.Snapshot.Candidates), len(got.Snapshot.Opinions))
	}
	_ = os.Remove(path)
}
