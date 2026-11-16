# 图号检索部署记录（2026-11-16）

## 改动内容

常规混合检索之前增加图号精确查找，问题里出现 `Fig. 12.3` / `图 12.3` 时，在授权知识库（有书名则按书名限定）内定位图题切片，带入同页相邻正文，并在重排时保留这组证据；图号有歧义时回落到常规检索。

| 文件 | 说明 |
| --- | --- |
| `internal/application/service/knowledgebase_search_figures.go` | 图号解析、候选选择、证据提升（新增） |
| `internal/application/repository/chunk_figures.go` | 按图题/书名/相邻切片查库（新增） |
| `internal/application/service/knowledgebase_search_figures_test.go` | 图号隔离测试（新增） |
| `internal/application/service/knowledgebase_search.go` | hybridSearch 接入图号证据；无结果判定纳入 figureEvidence |
| `internal/application/service/chat_pipeline/rerank.go` | `retainFigureEvidence`：重排后保住图号证据 |
| `internal/types/search.go` | `SearchResult.ExactFigureEvidence` |

## 构建

- 构建镜像：`weknora-builder:retrieved-vision-20261009`，源码只读挂载 `/src`，`-p 2`。
- 产物：`/tmp/WeKnora`，269,674,840 字节，MD5 `46e68aff5e14ce4e07d4370098f12b98`，构建时间 09:56（晚于最后改码 09:41）。
- 裸 `golang:1.26-bookworm` 构建失败（缺 `sqlite3.h`），不用于构建。

## 部署

容器内二进制替换（容器配置/挂载/环境变量全部保留）：

```
docker stop WeKnora-app
docker cp tmp/bin/WeKnora.figure-20261116 WeKnora-app:/app/WeKnora
docker start WeKnora-app
```

部署状态另存镜像标签：`weknora-app:figure-20261116`。

compose 侧固定（本机 `backups/cross-language-deploy-20261109-135521/release.json`，该目录被 .gitignore 忽略）：

- app: `weknora-app:figure-20261116`
- frontend: `weknora-ui:cross-language-button-20261110`（与实际运行一致）

## 验证（2026-11-16）

第 4 题原问法：「请返回《Civil Jet Aircraft Design》Fig. 12.3 原图。若目标机型为 80 座，它比正文所述样本范围的下限少多少座？给出样本范围。」

| 实例 | 结果 |
| --- | --- |
| 生产 18081（修复前） | 检索不到 Fig. 12.3，无图；样本范围不可得，无法算差值 |
| 验证实例 18082（新二进制） | 原图 + 100–500 座 + 少 20 座 |
| 生产 18081（部署后） | 原图 + 100–500 座 + 少 20 座 |

原图 URL `…/assets/a7bd09937c7827a9f175` 返回 `200 image/jpeg`、38,787 字节、JPEG 魔数 `ffd8ffe0`。

通用性用例：中文「图 12.3」、Fig. 18.1（4052X_18.pdf）、文件名提示、不存在的 Fig. 99.9（明确答无）、歧义 Figure 2.13（回落并分文档说明）、非图号折旧题（8%/年，未受影响的）均通过。

证据：`testdata/zongti2-20261113/figure-*`，脚本 `scripts/q4-figure-regression.py`。

## 已知边界

- 只覆盖「图/Fig」，表号（如 表 9.4）未走该通道。
- 单条问题图号超过 3 个时放弃图号查找。
- 图题必须位于切片内容开头。
- 书名定位要求问题中恰好一个《》；拆分版书依赖 `*_fm.pdf` 首页正文匹配书名。
- 图号歧义整体回落常规检索（刻意设计）。
- 图号证据会被提到候选最前，问题仅顺带提到某图时可能挤掉更优切片。

## 回滚

```
docker stop WeKnora-app
docker cp tmp/bin/WeKnora.prev-20261116 WeKnora-app:/app/WeKnora
docker start WeKnora-app
```

或从镜像 `weknora-app:cross-language-20261109-1355` 重建容器。
