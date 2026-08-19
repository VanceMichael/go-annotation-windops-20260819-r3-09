# BENZHI_README

## 项目说明

- 项目：VanceMichael/go-annotation-windops-20260819-r3-09
- 项目用途：WindOps is an offshore wind maintenance-window and permit coordination platform. It connects farm operators, marine coordinators, qualified crews, vessels and turbine engineers through a persisted workflow: forecast windows are confirmed, campaigns are approved, vessel permits are activated, work is dispatched, evidence is accepted, and audit/outbox records survive restarts.
- Go 工具链：`golang:1.22`
- 前端工具链：Node.js 20

## 标准构建、运行和测试命令

进入容器后执行：

```bash
# 编译
cd '/app' && GOTOOLCHAIN=local go build ./...
cd '/app/web' && npm install
cd '/app/web' && npm run build

# 启动
cd '/app' && GOTOOLCHAIN=local go run ./cmd/server
cd '/app/web' && npm run dev

# 测试
cd '/app' && GOTOOLCHAIN=local go test ./...
cd '/app/web' && npm test
```

## Docker 构建和进入容器

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh benzhi-task-199-amd64 linux/amd64
./build_benzhi_docker.sh benzhi-task-199-arm64 linux/arm64
docker run -it benzhi-task-199-amd64:latest
docker run -it --platform linux/arm64 benzhi-task-199-arm64:latest
```

## 题目验证命令

1. 预期退出码 0：`go test -race ./internal/policy -run "^TestCrewAssignmentsRejectOverlap$" -count=1`
2. 预期退出码 0：`go test -buildvcs=false -count=1 ./...`
3. 预期退出码 0：`go test -race ./... -count=1`
4. 预期退出码 0：`GOTOOLCHAIN=local go build -buildvcs=false ./... && GOTOOLCHAIN=local go vet ./...`
5. 预期退出码 0：`frontend_lock="$(find . -name node_modules -prune -o -name package-lock.json -print -quit)" && test -n "$frontend_lock" && frontend_dir="$(dirname "$frontend_lock")" && cd "$frontend_dir" && npm ci --offline --ignore-scripts --cache /npm-cache && npm test -- --run`
6. 预期退出码 0：`frontend_lock="$(find . -name node_modules -prune -o -name package-lock.json -print -quit)" && test -n "$frontend_lock" && frontend_dir="$(dirname "$frontend_lock")" && cd "$frontend_dir" && npm ci --offline --ignore-scripts --cache /npm-cache && npm run typecheck`
7. 预期退出码 0：`frontend_lock="$(find . -name node_modules -prune -o -name package-lock.json -print -quit)" && test -n "$frontend_lock" && frontend_dir="$(dirname "$frontend_lock")" && cd "$frontend_dir" && npm ci --offline --ignore-scripts --cache /npm-cache && npm run build`

## Bug 复现

Bug 现象、触发步骤和完整错误信息见 `BUG_REPRO.md`。
