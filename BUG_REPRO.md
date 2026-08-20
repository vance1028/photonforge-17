# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

一条校准操作员排班记录异常停在 queued，等到排班窗口结束后，worker 仍把它激活并加入当天测试台队列。请修复时间窗口与状态推进的协作，只允许当前有效的排班进入 active。不要修改测试文件，不得跳过用例或弱化断言。

## 含 Bug 版本

- 仓库：vance1028/photonforge-17
- 仓库地址：https://github.com/vance1028/photonforge-17.git
- parent SHA：26ab0781179ab3732e250c5cfa6dfed603f6553e

## 复现步骤

```bash
git clone -- https://github.com/vance1028/photonforge-17.git bug-repro
cd bug-repro
git checkout --detach 26ab0781179ab3732e250c5cfa6dfed603f6553e
go test ./internal/integration -run ^TestAssignmentWorkerLeavesEndedAssignmentsQueued$ -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run ^TestAssignmentWorkerLeavesEndedAssignmentsQueued$ -count=1 -v
=== RUN   TestAssignmentWorkerLeavesEndedAssignmentsQueued
    assignment_worker_test.go:37: status=active
--- FAIL: TestAssignmentWorkerLeavesEndedAssignmentsQueued (0.78s)
FAIL
FAIL	photonforge-calibration/internal/integration	0.782s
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
$ go test ./internal/integration -run ^TestAssignmentWorkerLeavesEndedAssignmentsQueued$ -count=1 -v
=== RUN   TestAssignmentWorkerLeavesEndedAssignmentsQueued
    assignment_worker_test.go:37: status=active
--- FAIL: TestAssignmentWorkerLeavesEndedAssignmentsQueued (0.78s)
FAIL
FAIL	photonforge-calibration/internal/integration	1.162s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

完成后，时间窗口与状态推进的协作，只允许当前有效的排班进入 active。这项业务结果由 TestAssignmentWorkerLeavesEndedAssignmentsQueued 的 red-to-green 变化确认，前后使用同一条定向命令且 post_fix 独立执行；该测试及其断言保持不变，也不能绕开它所覆盖的公开行为。
