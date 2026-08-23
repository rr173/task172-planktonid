# task172-planktonid — 浮游生物形态鉴定证据复核台

海洋生态研究者对显微图像对应的形态观察、测量值和分类依据进行复核，
形成可回溯的浮游生物鉴定结论。系统为样本建立观察卡片，记录壳体、棘刺、
细胞群等形态特征及测量范围；根据分类键筛选候选分类单元，显示支持和
排除证据；复核者确认、降级或拒绝候选后，样本鉴定以证据快照发布；
分类键更新只产生新的复核轮次。

## 业务闭环

1. **建样本**：创建观察卡片并绑定图像引用（SHA-256 哈希幂等合并）。
2. **记特征**：添加壳体/棘刺/细胞群等形态特征与测量值（单位冲突自动标记）。
3. **推候选**：分类键推断引擎按支持特征、排除特征、测量范围打分产出候选。
4. **审证据**：候选证据树逐项解释支持/排除依据。
5. **复核仲裁**：复核者独立提交意见；结论相反自动生成争议，第三方裁定。
6. **结论快照**：发布结论冻结当时的键版本、观察版本与证据快照；
   分类键更新仅开启新复核轮次，历史鉴定保持原证据。

## 标准命令

```bash
# 构建 / 静态检查 / 测试
CGO_ENABLED=0 GOTOOLCHAIN=local go build ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go vet   ./...
CGO_ENABLED=0 GOTOOLCHAIN=local go test  ./...

# 离线自检（真实写入 → 推断 → 争议仲裁 → 快照发布 → 重启恢复）
go run ./cmd/planktonid --smoke-test

# 启动服务
go run ./cmd/planktonid --addr :8080 --db task172-planktonid.db
```

## 浏览器证据复核工作台

服务根路径 `/` 提供实际可访问的鉴定证据复核页：创建样本观察卡片、添加形态特征与测量、按分类键推断候选、查看候选证据树（支持/排除依据）、提交复核意见并发布结论快照。页面通过同一服务的 `/api` 接口加载数据，不使用模拟数据或独立前后端；静态资源由 Go 二进制通过 `go:embed` 内嵌，单产物部署。

## API 入口（全部以 /api 前缀）

- 样本：`POST/GET /api/specimens`、`GET/PATCH /api/specimens/{id}`、
  `POST /api/specimens/{id}/seal`、`POST /api/specimens/{id}/submit-review`、
  `POST /api/specimens/{id}/images`
- 特征：`POST /api/specimens/{id}/features`、`GET /api/features/{id}`、
  `POST /api/features/{id}/measurements`、`POST /api/features/{id}/annotate`
- 分类键：`POST /api/keys`、`GET /api/keys`、`GET /api/keys/{id}`、
  `POST /api/keys/{id}/versions`
- 推断与候选：`POST /api/specimens/{id}/infer`、
  `GET /api/specimens/{id}/candidates`、`GET /api/candidates/{id}`、
  `POST/GET /api/candidates/{id}/evidence`、`GET /api/specimens/{id}/conflicts`
- 复核与争议：`POST /api/candidates/{id}/review`、`GET /api/review/queue`、
  `GET /api/disputes`、`POST /api/disputes/{id}/arbitrate`、
  `POST /api/disputes/{id}/dismiss`
- 结论与历史：`POST /api/specimens/{id}/conclusion`、
  `POST /api/conclusions/{id}/publish`、`GET /api/conclusions/{id}`、
  `GET /api/specimens/{id}/history`
- 统计与审计：`GET /api/stats`、`GET /api/audit/{entityType}/{entityId}`

## 持久化

SQLite（纯 Go 驱动 `modernc.org/sqlite`，CGO 无关），启动时幂等迁移；
关闭重开数据库可完整恢复样本、特征、候选、复核意见、争议与结论快照，
并恢复待复核队列与未完成推断。
