# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

同一名海上人员已经处于一个航次中，再创建时间重叠的编组仍显示可用。请修复重复占用检查并返回冲突航次。 只修改必要生产代码，不得新增、删除或修改测试文件，也不得跳过测试或放宽断言。

## 含 Bug 版本

- 仓库：VanceMichael/go-annotation-windops-20260819-r3-09
- 仓库地址：https://github.com/VanceMichael/go-annotation-windops-20260819-r3-09.git
- parent SHA：24eb59353fe6b32b22ca3111d2cc26350b57d4db

## 复现步骤

```bash
git clone -- https://github.com/VanceMichael/go-annotation-windops-20260819-r3-09.git bug-repro
cd bug-repro
git checkout --detach 24eb59353fe6b32b22ca3111d2cc26350b57d4db
go test -race ./internal/policy -run "^TestCrewAssignmentsRejectOverlap$" -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -race ./internal/policy -run "^TestCrewAssignmentsRejectOverlap$" -count=1
--- FAIL: TestCrewAssignmentsRejectOverlap (0.00s)
    policy_test.go:40: expected denial crew_double_booked, got {Allowed:true Code:ok Message:crew assignment does not overlap Quantity:0 IDs:[] RetryAt:0001-01-01 00:00:00 +0000 UTC}
FAIL
FAIL	windops/internal/policy	0.058s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -race ./internal/policy -run "^TestCrewAssignmentsRejectOverlap$" -count=1
--- FAIL: TestCrewAssignmentsRejectOverlap (0.00s)
    policy_test.go:40: expected denial crew_double_booked, got {Allowed:true Code:ok Message:crew assignment does not overlap Quantity:0 IDs:[] RetryAt:0001-01-01 00:00:00 +0000 UTC}
FAIL
FAIL	windops/internal/policy	0.005s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后逐字执行 go test -race ./internal/policy -run '^TestCrewAssignmentsRejectOverlap$' -count=1 必须通过，main 上同一命令必须失败，单独回退 gold 关键修改后必须重新失败。
gold 上 go test ./... -count=1、go test -race ./... -count=1、go vet ./... 和 go build ./... 必须通过。
前端 npm test -- --run、npm run typecheck 和 npm run build 必须通过，Docker 镜像必须能构建、启动并通过健康检查。
只修改必要生产代码，不得新增、删除或修改测试文件，也不得跳过测试或放宽断言。
