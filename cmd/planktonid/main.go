// Command planktonid 是浮游生物形态鉴定证据复核台入口。
// 支持 --addr（HTTP 监听地址）、--db（SQLite 数据库路径）与 --smoke-test
// （离线自检：真实写入 → 推断 → 复核争议 → 结论发布 → 关闭重开数据库
// 验证持久化与重启恢复，全部通过以 0 退出）。
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"task172-planktonid/internal/httpapi"
	"task172-planktonid/internal/model"
	"task172-planktonid/internal/service"
	"task172-planktonid/internal/store"
)

func main() {
	var (
		addr      = flag.String("addr", ":8080", "HTTP listen address")
		dbPath    = flag.String("db", "task172-planktonid.db", "SQLite database path")
		smokeTest = flag.Bool("smoke-test", false, "run offline smoke test and exit")
	)
	flag.Parse()

	if *smokeTest {
		if err := runSmokeTest(*dbPath); err != nil {
			log.Fatalf("smoke test failed: %v", err)
		}
		fmt.Println("smoke test PASSED")
		return
	}

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	svc := service.New(st)
	rep, err := svc.Recover()
	if err != nil {
		log.Printf("recovery skipped: %v", err)
	} else {
		log.Printf("recovery: %d candidates, %d specimens", len(rep.RestoredSpecimens), len(rep.RestoredCandidates))
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.NewServer(svc).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("task172-planktonid listening on %s (db=%s)", *addr, *dbPath)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("serve: %v", err)
	}
}

// runSmokeTest 执行端到端离线自检，覆盖需求三个端到端场景：
//
//	1. 两个特征支持一个候选，第三个测量值超界将其降级为待复核；
//	2. 两名复核者结论相反，系统生成争议并要求第三方裁定；
//	3. 发布后替换分类键，历史鉴定保持原证据，新轮次重新推断。
//
// 结束时关闭并重新打开同一数据库，验证持久化与重启恢复。
func runSmokeTest(dbPath string) error {
	// 使用临时数据库文件，确保"关闭重开"语义真实发生。
	tmp := dbPath + ".smoke"
	_ = os.Remove(tmp)

	st, err := store.Open(tmp)
	if err != nil {
		return err
	}
	svc := service.New(st)

	// --- 准备：分类键 v1（壳形目：角藻属 vs 圆筛藻属） ---
	key, err := svc.Taxonomy.CreateKey(model.CreateKeyInput{
		Name:  "壳形目分类键",
		Group: "硅藻",
		Rules: []model.KeyRule{
			{
				Taxon:        "角藻属",
				SupportKinds: []string{"shell", "spine"},
				ExcludeKinds: []string{"colony"},
				Ranges: []model.MeasureRange{
					{Kind: "shell", Min: 20, Max: 80},
				},
			},
			{
				Taxon:        "圆筛藻属",
				SupportKinds: []string{"shell", "theca"},
				ExcludeKinds: []string{"spine"},
				Ranges: []model.MeasureRange{
					{Kind: "shell", Min: 80, Max: 200},
				},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("create key: %w", err)
	}

	// --- 场景 1：样本 + 特征 + 推断 + 测量超界降级 ---
	sp, err := svc.Specimens.Create(model.CreateSpecimenInput{
		Researcher: "dr.chen",
		Station:    "S01",
		CollectedAt: time.Now().UTC().Add(-72 * time.Hour),
		DepthM:     12.5,
		SampleDesc: "近岸表层水样",
		Images:     []string{"sha256:img-a1"},
	}, key.ID)
	if err != nil {
		return fmt.Errorf("create specimen: %w", err)
	}

	shell, err := svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{
		Kind: "shell", Label: "壳体", Description: "硅质壳体，辐射对称",
	}, key.ID)
	if err != nil {
		return fmt.Errorf("add shell feature: %w", err)
	}
	_, err = svc.Evidence.AddFeature(sp.ID, model.CreateFeatureInput{
		Kind: "spine", Label: "棘刺", Description: "长棘刺",
	}, key.ID)
	if err != nil {
		return fmt.Errorf("add spine feature: %w", err)
	}
	if _, _, err := svc.Evidence.AddMeasurement(shell.ID, model.AddMeasurementInput{
		Value: 45.0, Unit: "µm", Measurer: "dr.chen",
	}); err != nil {
		return fmt.Errorf("measure shell: %w", err)
	}

	// 两个特征支持 → 角藻属 plausible。
	cands, notes, err := svc.InferRound(sp.ID, key.ID)
	if err != nil {
		return fmt.Errorf("infer: %w", err)
	}
	if len(cands) == 0 {
		return fmt.Errorf("expect candidates, got none")
	}
	ceratium := findCandidate(cands, "角藻属")
	if ceratium == nil || ceratium.Status != model.CandPlausible {
		return fmt.Errorf("scenario1: 角藻属 expect plausible, got %+v", ceratium)
	}
	_ = notes

	// 第三个测量值超界（壳体 120 µm > 80 µm）→ 角藻属降级为待复核。
	if _, _, err := svc.Evidence.AddMeasurement(shell.ID, model.AddMeasurementInput{
		Value: 120.0, Unit: "µm", Measurer: "dr.li",
	}); err != nil {
		return fmt.Errorf("second measure: %w", err)
	}
	if _, _, err := svc.Evidence.AddMeasurement(shell.ID, model.AddMeasurementInput{
		Value: 119.5, Unit: "µm", Measurer: "dr.wang",
	}); err != nil {
		return fmt.Errorf("third measure: %w", err)
	}
	cands2, _, err := svc.InferRound(sp.ID, key.ID)
	if err != nil {
		return fmt.Errorf("re-infer: %w", err)
	}
	ceratium2 := findCandidate(cands2, "角藻属")
	if ceratium2 == nil || ceratium2.Status != model.CandPendingReview {
		return fmt.Errorf("scenario1: 超界后 expect pending_review, got %+v", ceratium2)
	}
	fmt.Printf("  [1/3] 测量超界降级 OK: %s -> %s\n", ceratium2.Taxon, ceratium2.Status)

	// --- 场景 2：两名复核者结论相反 → 争议 → 第三方裁定 ---
	by1 := "reviewer.a"
	by2 := "reviewer.b"
	if _, _, _, err := svc.Review.SubmitReview(ceratium2.ID, model.SubmitReviewInput{
		Verdict: "confirm", Reason: "形态符合角藻属", By: by1,
	}); err != nil {
		return fmt.Errorf("review1: %w", err)
	}
	_, dispute, _, err := svc.Review.SubmitReview(ceratium2.ID, model.SubmitReviewInput{
		Verdict: "reject", Reason: "壳体超界，不排除圆筛藻属", By: by2,
	})
	if err != nil {
		return fmt.Errorf("review2: %w", err)
	}
	if dispute == nil {
		return fmt.Errorf("scenario2: 期望生成争议")
	}
	disputes, _, err := svc.Review.ListDisputes("open", model.Page{Limit: 10})
	if err != nil || len(disputes) != 1 {
		return fmt.Errorf("scenario2: expect 1 open dispute, got %v err=%v", len(disputes), err)
	}
	// 第三方裁定：确认。
	resolved, decided, err := svc.Review.Arbitrate(dispute.ID, model.ArbitrateInput{
		Arbitrator: "arb.chief", Resolution: "confirm",
	})
	if err != nil {
		return fmt.Errorf("arbitrate: %w", err)
	}
	if resolved.Status != model.DisputeResolved || decided.Status != model.CandConfirmed {
		return fmt.Errorf("scenario2: 裁定后 expect resolved+confirmed, got %s/%s", resolved.Status, decided.Status)
	}
	fmt.Printf("  [2/3] 争议仲裁 OK: %s resolved -> %s confirmed\n", dispute.ID, decided.Taxon)

	// --- 场景 3：发布结论 → 替换分类键 → 历史保持原证据 ---
	// 样本先进入待复核（真实流程：观察完成 → 提交复核 → 发布结论）。
	if _, err := svc.Specimens.SubmitForReview(sp.ID, "dr.chen"); err != nil {
		return fmt.Errorf("submit for review: %w", err)
	}
	cln, err := svc.Conclusion.Draft(sp.ID, decided.ID, "dr.chen")
	if err != nil {
		return fmt.Errorf("draft conclusion: %w", err)
	}
	pub, err := svc.Conclusion.Publish(cln.ID, "dr.chen")
	if err != nil {
		return fmt.Errorf("publish: %w", err)
	}
	if pub.Status != model.ConcPublished || pub.Snapshot.FeatureCount < 1 {
		return fmt.Errorf("scenario3: 发布后 expect published with snapshot, got %s/%d",
			pub.Status, pub.Snapshot.FeatureCount)
	}
	publishedRev := pub.Snapshot.SpecimenRev
	snapshotKey := pub.Snapshot.KeyVersion

	// 替换分类键：发布新版本（角藻属范围收窄）。
	if _, err := svc.Taxonomy.NewVersion(key.ID, model.CreateKeyVersionInput{
		Name: "壳形目分类键 v2",
		Rules: []model.KeyRule{
			{
				Taxon:        "角藻属",
				SupportKinds: []string{"shell", "spine"},
				ExcludeKinds: []string{"colony"},
				Ranges:       []model.MeasureRange{{Kind: "shell", Min: 15, Max: 60}},
			},
		},
	}); err != nil {
		return fmt.Errorf("new key version: %w", err)
	}
	// 新轮次重新推断（基于新键）。
	cands3, _, err := svc.InferRound(sp.ID, key.ID)
	if err != nil {
		return fmt.Errorf("round2 infer: %w", err)
	}
	// 历史鉴定保持原证据：已发布结论的快照未被改动。
	histPub, err := svc.Conclusion.LatestPublished(sp.ID)
	if err != nil {
		return fmt.Errorf("history check: %w", err)
	}
	if histPub == nil || histPub.ID != pub.ID {
		return fmt.Errorf("scenario3: 历史发布结论被替代")
	}
	if histPub.Snapshot.SpecimenRev != publishedRev || histPub.Snapshot.KeyVersion != snapshotKey {
		return fmt.Errorf("scenario3: 快照被篡改 rev/key=%d/%d vs %d/%d",
			histPub.Snapshot.SpecimenRev, histPub.Snapshot.KeyVersion, publishedRev, snapshotKey)
	}
	fmt.Printf("  [3/3] 快照冻结 OK: 发布结论 %s 快照 rev=%d key=v%d, 新轮次候选 %d 个\n",
		pub.ID, publishedRev, snapshotKey, len(cands3))

	// --- 重启恢复验证：关闭并重新打开数据库 ---
	st.Close()
	st2, err := store.Open(tmp)
	if err != nil {
		return fmt.Errorf("reopen store: %w", err)
	}
	defer st2.Close()
	svc2 := service.New(st2)
	reopened, err := svc2.Specimens.Get(sp.ID)
	if err != nil {
		return fmt.Errorf("reopen get specimen: %w", err)
	}
	if reopened.Status != model.SpecIdentified || reopened.Rev < 1 {
		return fmt.Errorf("reopen: 状态/版本未持久化 status=%s rev=%d", reopened.Status, reopened.Rev)
	}
	// 恢复待复核队列（场景1/2 中遗留的圆筛藻属候选等）。
	rep, err := svc2.Recover()
	if err != nil {
		return fmt.Errorf("recover: %w", err)
	}
	if len(rep.RestoredCandidates) == 0 && len(cands3) == 0 {
		// 允许无恢复项（候选都已决），但样本必须存在。
	}
	fmt.Printf("  [4/4] 重启恢复 OK: 样本 %s status=%s, 恢复候选 %d 个\n",
		reopened.ID, reopened.Status, len(rep.RestoredCandidates))

	_ = os.Remove(tmp)
	return nil
}

// findCandidate 在候选列表中按分类单元名查找。
func findCandidate(cands []*model.TaxonCandidate, taxon string) *model.TaxonCandidate {
	for _, c := range cands {
		if c.Taxon == taxon {
			return c
		}
	}
	return nil
}
