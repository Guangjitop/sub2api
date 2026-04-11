# Antigravity `No available accounts` 事故复盘（2026-04-11）

## 现象
- 客户端请求 `/v1/chat/completions` 或 `/antigravity/v1/messages` 间歇/持续返回：
  - `No available accounts: no available accounts`
  - 或 `All available accounts exhausted`
- 运维侧可见分组账号被快速打空（无可调度账号）。

## 触发条件
- 账号平台：`antigravity`
- 账号类型：`oauth`
- 上游返回 `401`（典型消息：`Invalid bearer token`）
- 流量走 OpenAI 兼容入口时更容易放大该问题。

## 根因
`RateLimitService.HandleUpstreamError` 对 `401` 的处理里：
- 原逻辑将 `antigravity oauth` 走“直接 `SetError` 永久置错”路径；
- 当分组内账号连续命中 401 后，账号状态会从 `active` 变成 `error`，最终导致分组无可调度账号，返回 `No available accounts`。

## 修复方案（已落地）
1. 代码修复：
- 将 `antigravity oauth` 的 `401` 处理改为与其他 OAuth 一致：
  - 失效 token 缓存
  - 强制 `expires_at` 过期
  - 设置 `temp_unschedulable`（短冷却）
  - **不再直接 `SetError`**

2. 测试补齐：
- 更新单测，明确约束 `antigravity oauth 401` 必须走临时不可调度分支，避免回归。

## 变更文件
- `backend/internal/service/ratelimit_service.go`
- `backend/internal/service/ratelimit_service_401_test.go`

## 运维建议（防止再次放大）
1. 将 `rate_limit.oauth_401_cooldown_minutes` 设为较小值（建议 `1`），避免账号长时间全部冷却。
2. 发生集中 401 时优先执行：
- 账号重新授权（刷新 token）
- 后台清理账号错误/临时不可调度
3. 若上游持续 401，问题在凭证有效性，不在调度器本身。

## 回归验证要点
1. 触发 401 后，账号应保持 `status=active`。
2. 触发 401 后，账号应写入 `temp_unschedulable_until` 与 `temp_unschedulable_reason`。
3. 冷却过后账号可再次进入调度；不应出现“永久 error 打死”导致的 `No available accounts`。
