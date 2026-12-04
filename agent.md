# Agent 开发规范 — Nexora

> **此文档面向所有 AI Agent（包括但不限于 Claude、GPT、Copilot、Cursor 等），在参与本项目开发时必须严格遵守以下规范。违反规范的代码将被拒绝合并。**

---

## 1. 分支模型（强制执行）

### 1.1 分支层级

```
main        ← 稳定发布分支，禁止直接提交，禁止直接推送
  ↑ PR only
develop     ← 开发集成分支，禁止直接提交
  ↑ PR only
feature/*   ← 功能开发分支，从 develop 创建
fix/*       ← 缺陷修复分支，从 develop 创建
```

### 1.2 绝对禁令

| 禁止行为 | 原因 |
|----------|------|
| ❌ 直接在 `main` 上提交 | `main` 是稳定发布分支 |
| ❌ 直接在 `develop` 上提交 | `develop` 通过 PR 集成 |
| ❌ 从 `main` 创建分支 | 所有开发分支必须从 `develop` 创建 |
| ❌ 将 feature 分支直接 PR 到 `main` | 必须先合入 `develop`，再从 `develop` PR 到 `main` |
| ❌ force push 到 `main` 或 `develop` | 保护分支历史完整性 |
| ❌ 修改已合并到 `main` 的数据库迁移 | 必须新增 migration |

### 1.3 标准工作流程（Agent 必须执行）

```bash
# Step 1: 确保本地 develop 是最新的
git checkout develop
git pull origin develop

# Step 2: 从 develop 创建新分支（命名见 1.4）
git checkout -b feature/<scope>-<summary>

# Step 3: 开发并提交（commit 规范见第 2 节）

# Step 4: 推送分支到 GitHub
git push -u origin feature/<scope>-<summary>

# Step 5: 创建 Pull Request（feature/* → develop）
#         使用 GitHub CLI 或 Web 界面创建 PR
#         PR 标题和描述见第 3 节

# Step 6: PR 合入 develop 后，由维护者创建 develop → main 的发布 PR
```

### 1.4 分支命名规范

```
feature/<模块>-<简短描述>     # 新功能，如 feature/auth-2fa-enforcement
fix/<模块>-<简短描述>         # 缺陷修复，如 fix/bonus-round-rounding
```

模块名：`auth`, `teams`, `projects`, `tasks`, `reviews`, `contributions`, `bonus`, `web`, `api`, `db`, `infra`

---

## 2. 提交信息规范（Conventional Commits）

### 2.1 格式

```
<type>(<scope>): <简短描述>
```

### 2.2 允许的 type

| type | 用途 |
|------|------|
| `feat` | 新功能 |
| `fix` | 缺陷修复 |
| `refactor` | 重构（不改变行为） |
| `test` | 测试 |
| `docs` | 文档 |
| `chore` | 构建、依赖等杂项 |
| `build` | 构建系统变更 |
| `ci` | CI 配置变更 |
| `perf` | 性能优化 |

### 2.3 scope

使用受影响模块名：`auth`, `teams`, `projects`, `tasks`, `reviews`, `contributions`, `bonus`, `web`, `api`, `db`, `infra`

跨多个模块时使用 `alpha` 或 `release`。

### 2.4 示例

```
feat(bonus): add fail-closed funding-round schema v9
fix(api): reject duplicate source copies before the API build
docs(readme): restructure README as project overview
chore(release): set version to 0.1.0-alpha.4 and record changelog
```

---

## 3. Pull Request 规范

### 3.1 PR 目标（强制）

```
feature/* 或 fix/*  →  develop  （必须）
develop             →  main     （仅维护者，发布时）
```

### 3.2 PR 标题格式

与 commit 标题相同：`<type>(<scope>): <summary>`

### 3.3 PR 描述必须包含

```markdown
## 变更说明
<简述改了什么、为什么改>

## 验证命令
<本地执行的验证步骤，如 make verify / make test / make e2e>

## 数据库变更
<迁移文件名或 "无">

## 风险说明
<破坏性变更、回滚方案、已知限制>
```

### 3.4 PR 合并要求

- [ ] 所有 CI 检查通过
- [ ] 数据库迁移已测试（如有）
- [ ] 无 Secret 泄漏（`make secret-scan`）
- [ ] 无重复源文件（`make source-hygiene`）

---

## 4. 代码要求

### 4.1 Agent 必须遵守

- **权限在后端强制执行**。前端隐藏按钮不构成权限控制。
- **所有团队数据查询必须显式限定 `team_id`。**
- **业务状态变化必须写入审计记录**，并使用事务保证一致性。
- **金额使用整数最小货币单位或 PostgreSQL `numeric`，禁止 `float`。**
- **时间以 UTC 存储**，展示时转换。
- **新增或修改接口时先更新 `docs/api/openapi.yaml`**，再生成前端类型。
- **不引入 Mock 数据冒充真实实现**。未完成功能必须明确标注 `// TODO:`。

### 4.2 安全红线

- 禁止提交 `.env`、令牌、私钥、数据库密码或真实个人数据。
- 仅 `.env.example` 可以包含无害的开发默认值。
- 发现凭据泄漏时，先在 GitHub 撤销/轮换，再处理 Git 历史，不要只删除文件。

---

## 5. 数据库迁移

### 5.1 迁移文件

- 路径：`apps/api/internal/database/migrations/NNNNN_description.sql`
- 每个迁移必须包含 `-- +goose Up` 与 `-- +goose Down`
- 已合并到 `main` 的迁移不得修改；新增变更使用新 migration

### 5.2 涉及数据库时的 Agent 验证步骤

```bash
make migrate-up
make migrate-status
cd apps/api && TEST_DATABASE_URL="..." go test -tags=integration ./...
```

---

## 6. 本地验证命令

### 6.1 提交前必须执行

```bash
make lint              # 代码规范检查（Go + ESLint + Prettier + TypeScript）
make test              # 单元测试（Go + Vitest）
make build             # 前后端构建
make secret-scan       # 密钥泄漏扫描
make source-hygiene    # 重复源文件检查
```

### 6.2 完整验证

```bash
make verify            # 执行 lint + test + build + api-check + secret-scan + source-hygiene
make e2e               # Playwright E2E 测试（使用独立数据库）
```

---

## 7. 项目结构速查

```
Nexora/
├── apps/
│   ├── api/                        # Go 后端 API（Chi + pgx）
│   │   ├── cmd/                    # 入口（server、migrate、bootstrap）
│   │   └── internal/
│   │       ├── database/migrations/ # Goose SQL 迁移
│   │       ├── handler/            # HTTP handler
│   │       ├── middleware/         # 认证、授权中间件
│   │       ├── model/              # 数据模型
│   │       └── service/            # 业务逻辑
│   └── web/                        # Vue 3 前端（Vite + Tailwind CSS）
│       └── src/
│           ├── components/         # 组件
│           ├── composables/        # 组合式函数
│           ├── views/              # 页面
│           ├── router/             # 路由
│           └── stores/             # Pinia 状态管理
├── docs/
│   ├── api/openapi.yaml            # API 契约
│   ├── product/                    # 产品需求文档
│   ├── development/                # 开发文档
│   └── operations/                 # 部署运维文档
├── infra/                          # 容器、脚本
├── Makefile                        # 开发命令入口
├── start                           # 一键启动脚本
├── CONTRIBUTING.md                 # 贡献指南
└── agent.md                        # 本文件 — Agent 开发规范
```

---

## 8. 快速检查清单（Agent 每次提交前过一遍）

- [ ] 我是否从 `develop` 创建了分支？（不是 `main`）
- [ ] 我的分支命名是否符合 `feature/<scope>-<desc>` 或 `fix/<scope>-<desc>`？
- [ ] 我的 commit 是否符合 Conventional Commits？
- [ ] 我是否执行了 `make lint` 且通过？
- [ ] 我是否执行了 `make test` 且通过？
- [ ] 我是否执行了 `make build` 且通过？
- [ ] 有数据库变更时，我是否测试了 `make migrate-up`？
- [ ] 我的 PR 目标是 `develop` 吗？（不是 `main`）
- [ ] 我是否检查了没有提交敏感信息（`.env`、密码、令牌）？
- [ ] 新增 API 时，我是否更新了 `docs/api/openapi.yaml`？

---

> **此规范自创建之日起生效。所有 AI Agent 必须遵守，违反者代码将被拒绝合并。**