# BENZHI_README — 评测说明（task172-planktonid）

浮游生物形态鉴定证据复核台：样本观察、分类键推断、证据复核、争议仲裁
与结论快照发布，SQLite 持久化，重启恢复。

## 构建与门禁命令

```bash
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...
go run ./cmd/planktonid --smoke-test
```

`--smoke-test` 契约：真实创建分类键与样本 → 添加特征与测量 →
分类键推断（两特征支持 + 测量超界降级）→ 两名复核者对立意见生成争议 →
第三方裁定确认 → 结论草案 → 发布（冻结快照）→ 替换分类键（历史快照不变、
新轮次重新推断）→ 关闭并重开数据库验证持久化与重启恢复 → 0 退出码。

## 双架构 Docker 验证

```bash
bash build_benzhi_docker.sh my-project linux/amd64
docker run --rm --platform linux/amd64 my-project --smoke-test

bash build_benzhi_docker.sh my-project linux/arm64
docker run --rm --platform linux/arm64 my-project --smoke-test
```

Dockerfile 已设 ENTRYPOINT+CMD，运行只传 `--smoke-test` 标志，
不要追加路径参数。

## HTTP 服务与浏览器工作台

`go run ./cmd/planktonid --addr :8080 --db task172-planktonid.db`，
全部路由以 `/api` 前缀（详见 README.md）。SQLite 文件即数据库，
可重启恢复全部业务状态。

根路径 `/` 提供实际可访问的证据复核工作台：创建样本观察卡片、
添加形态特征与测量、按分类键推断候选、查看候选证据树、提交复核意见
并发布结论；页面只消费同一服务的 `/api` 数据，不使用模拟数据或独立
前端后端（静态资源由 Go 二进制 go:embed 内嵌）。
