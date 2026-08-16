# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

帮我排查一个短信留档被改写的问题，先不要动代码。

平台给工程师和备件管理员发短信，并把发送记录留档。值班室大屏要展示这些记录，展示时收件人编号会做打码，只留前三位。现在的问题是：只要有人打开过一次大屏的通知记录视图，留档里的收件人就被永久改成了打码后的值；之后按工程师编号查“这个人到底有没有被叫到”，查出来是 0 条，审计追溯不到真实收件人。没打开过大屏之前查是正常的 1 条。

工单超时自动转派发出的两条通知、以及备件低于安全线时发给备件管理员的通知，都有同样的现象。大屏本身反复刷新看不出异常。

请定位根因：具体的 Go 文件、具体符号、它的错误行为，以及这个行为为什么会让留档数据被大屏的打码逻辑改写、进而导致按收件人精确查询查不到记录。请给出实际代码阅读或定向复现证据。先只给排查结论，不要修改目标仓库里的代码。

## 含 Bug 版本

- 仓库：11DingKing/goS12-04
- 仓库地址：https://github.com/11DingKing/goS12-04.git
- parent SHA：5edb6b27885822415b09efc6f2e8ca9435fd68a3

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/goS12-04.git bug-repro
cd bug-repro
git checkout --detach 5edb6b27885822415b09efc6f2e8ca9435fd68a3
go test ./internal/service -run "^TestNotificationAuditSurvivesWallBoardView$|^TestInventoryNotificationAuditLookup$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/service -run "^TestNotificationAuditSurvivesWallBoardView$|^TestInventoryNotificationAuditLookup$" -count=1 -v
=== RUN   TestNotificationAuditSurvivesWallBoardView
    notification_log_test.go:70: stored notification log must keep the real recipients, got map[eng*********:2]
--- FAIL: TestNotificationAuditSurvivesWallBoardView (0.09s)
=== RUN   TestInventoryNotificationAuditLookup
    notification_log_test.go:115: after rendering the wall board: expected 1 inventory notification, got 0
--- FAIL: TestInventoryNotificationAuditLookup (0.00s)
FAIL
FAIL	batteryops/internal/service	0.111s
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
$ go test ./internal/service -run "^TestNotificationAuditSurvivesWallBoardView$|^TestInventoryNotificationAuditLookup$" -count=1 -v
=== RUN   TestNotificationAuditSurvivesWallBoardView
    notification_log_test.go:70: stored notification log must keep the real recipients, got map[eng*********:2]
--- FAIL: TestNotificationAuditSurvivesWallBoardView (0.08s)
=== RUN   TestInventoryNotificationAuditLookup
    notification_log_test.go:115: after rendering the wall board: expected 1 inventory notification, got 0
--- FAIL: TestInventoryNotificationAuditLookup (0.00s)
FAIL
FAIL	batteryops/internal/service	0.086s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

准确定位 internal/notify/notify.go 中的 (*SMSNotifier).Messages，并指出触发点是 internal/service/service.go 中 (*Service).NotificationHistory 对 msgs[i].To 的就地赋值
说明返回值与内部 messages 共享底层数组（完整切片表达式只收紧容量、未复制元素），因此就地打码写回了留档
说明为何 (*Service).NotificationsFor 按 m.To 精确比较后返回 0 条，以及为何大屏重复渲染看不出异常
结论附实际代码阅读或定向复现证据；目标仓库保持零改动
