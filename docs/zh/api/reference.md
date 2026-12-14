# API 参考

本文档记录 `steam-go` 当前公开的 API 分组和使用边界。更完整的方法签名以源码和 Go 文档为准。

## Generated 覆盖报告

- [Generated API 覆盖报告](../../api/coverage.generated.md)
- [API 覆盖差异](../../api/coverage-diff.md)

这些报告会对比 Steam 公开 `GetSupportedAPIList` inventory、SDK endpoint 常量和 `api/*` service methods。`extra_sdk` 是 drift 信号，不是自动删除要求。

## API 分组

当前 `client.API.*` 下包含这些服务分组：

- `client.API.AccountCartService`
- `client.API.AuthenticationService`
- `client.API.BillingService`
- `client.API.CommunityService`
- `client.API.ContentServerDirectoryService`
- `client.API.FamilyGroupsService`
- `client.API.GameServersService`
- `client.API.LoyaltyRewardsService`
- `client.API.MobileNotificationService`
- `client.API.NewsService`
- `client.API.PlayerService`
- `client.API.QuestService`
- `client.API.SaleFeatureService`
- `client.API.StoreBrowseService`
- `client.API.StoreCatalogService`
- `client.API.StorePreferencesService`
- `client.API.StoreService`
- `client.API.StoreTopSellersService`
- `client.API.SteamDirectory`
- `client.API.SteamApps`
- `client.API.SteamChartsService`
- `client.API.SteamNews`
- `client.API.SteamNotificationService`
- `client.API.SteamUser`
- `client.API.SteamUserOAuth`
- `client.API.SteamUserStats`
- `client.API.SteamWebAPIUtil`
- `client.API.UserAccountService`
- `client.API.UserReviewsService`
- `client.API.UserStoreVisitService`
- `client.API.WishlistService`

## Web Helper

`client.Web.*` 提供一小组官方 Steam Web API 之外的只读 Web helper：

- `client.Web.Storefront.GetAppDetails` / `GetAppDetailsRaw`
- `client.Web.Storefront.GetResolvedAppDetails` / 本地 `storefront.ResolveAppDetails` 用于验证请求 AppID 身份，详见 [AppDetails 警告](../web/reference.md#appdetails-身份警告)。
- `client.Web.Storefront.GetPackageDetails` / `GetPackageDetailsRaw`
- `client.Web.Storefront.GetAppReviews` / `GetAppReviewsRaw`
- `client.Web.Storefront.ListAppReviews`
- `client.Web.Storefront.CollectAppReviews`
- `client.Web.Storefront.GetAppDetailsBatch`
- `client.Web.Community.GetInventory` / `GetInventoryRaw`
- `client.Web.Community.ListInventory`
- `community.JoinInventoryDescriptions`
- `client.Web.Market.GetPriceOverview` / `GetPriceOverviewRaw`
- `client.Web.Market.GetPriceOverviewBatch`

说明：

- Web helper 只读，不会注入 Steam Web API 的 `key` 或 `access_token`。
- paginator 和 batch helper 复用底层单项方法的 timeout、retry、rate limit、body cap、proxy、cookie jar 与 traffic policy。
- `CollectAppReviews` 必须显式设置 `MaxPages` 或 `MaxReviews`。
- `JoinInventoryDescriptions` 是纯本地 helper，不会发起请求。
- batch helper 保持输入顺序，并通过 per-item error 表示单项失败。
- Community inventory helper 不负责登录、不刷新 cookie，也不保证能访问 private inventory。

### Storefront 规范化

为保持兼容，`GetAppDetails` 继续保留原始的 `SupportedLanguages string` 和
`ReleaseDate *StoreReleaseDate` 字段。业务需要稳定 typed value 时，可以调用纯本地 helper：

```go
release := storefront.NormalizeReleaseDate(details.ReleaseDate)
languages := storefront.ParseSupportedLanguages(details.SupportedLanguages)
```

- `NormalizeReleaseDate` 返回 `day`、`month`、`quarter`、`year`、`tba`、
  `none` 或 `unknown`。只有 day precision 会设置 `ExactDate`；较粗粒度返回
  inclusive UTC calendar-date range。`ComingSoon` 与 precision 正交，未知文本保留在 `RawText`。
- `LookupLanguage` 支持 steam-go canonical code、Steam API code、Steam Web code、
  Storefront name 和已记录 alias；`LanguageDefinitions` 返回 registry copy。
- `ParseSupportedLanguages` 保留未知语言，并把 Steam full-audio footnote 解析为
  三态 `FullAudio` pointer。因为 appdetails 无法可靠恢复对应列，`Interface` 和
  `Subtitles` 保持 nil。
- canonical `Code` 是 steam-go 的规范化策略，不等同于 Valve 的
  `SteamAPICode` 或 `SteamWebCode`。

## 重点覆盖

`AuthenticationService` 覆盖低层 auth-session API：

- `GetPasswordRSAPublicKey`
- `BeginAuthSessionViaCredentials`
- `BeginAuthSessionViaQR`
- `GetAuthSessionInfo`
- `GetAuthSessionRiskInfo`
- `NotifyRiskQuizResults`
- `UpdateAuthSessionWithMobileConfirmation`
- `UpdateAuthSessionWithSteamGuardCode`
- `PollAuthSessionStatus`

说明：

- 这些 helper 是低层 API coverage，不提供完整登录业务流程，不保存用户密码，不绕过 Steam Guard，也不会自动回答风险校验。
- `NotifyRiskQuizResults` 只提交调用方显式提供的 risk quiz 结果。

`ContentServerDirectoryService` 覆盖只读内容分发目录接口：

- `GetCDNForVideo`
- `GetClientUpdateHosts`
- `GetDepotPatchInfo`
- `GetServersForSteamPipe`

说明：

- 这些 helper 只暴露 CDN/video、Steam client update hosts、depot patch availability 和 SteamPipe server candidates 等低层目录元数据。
- 它们不实现 CDN 下载器、depot patcher、manifest resolver 或 SteamPipe client。
- `GetCDNForVideo` 的响应主体保留为 `json.RawMessage`，因为公开 payload shape 还不够稳定。

`GameServersService` 覆盖游戏服务器候选发现接口：

- `GetServerList`

说明：

- `GetServerList` 通过 `IGameServersService/GetServerList/v1` 使用 Steam Web API 凭证和可选 Master Server 风格 filter 发现候选服务器。
- 常用过滤条件建议用 `gameserversservice.NewFilter().AppID(730).Secure().NotEmpty().String()` 构造；高级上游过滤可以通过 `Raw(key, value)` 兜底。
- 它适合做服务器发现，不替代 A2S。需要严格实时状态时，应继续对返回地址使用 `addons/a2s` 查询。
- 上游 filter 结果是 best-effort；重要条件应在本地或 A2S 查询后再次校验。

`StoreBrowseService` 覆盖商店浏览 metadata：

- `GetContentHubConfig`
- `GetItems`

说明：

- `GetItems` 通过 `storebrowseservice.GetItemsRequest` 传入 typed `input_json`。
- 设置 `StoreBrowseDataRequest.IncludeSupportedLanguages` 后可从 `StoreItem.SupportedLanguages` 读取语言支持，也可以同时请求素材。每条 `SupportedLanguage` 保留两类数字语言 ID 和三项可选标记。转换方式见 [Web 参考中的 storefront.StoreBrowseLanguage](../web/reference.md)。
- `assets` 字段使用 `map[string]string`，以适应 Steam 增减资源 key。
- `related_items`、`categories` 等复杂易变子树保留为 `json.RawMessage`。

`PlayerService` 覆盖了常用玩家资料、徽章、装饰物、最近游戏、成就进度、Steam 等级等接口。

其中徽章、等级等 Valve 公开 Web API reference 已列出的方法属于稳定 official
surface；`GetProfileItemsEquipped`、`GetAnimatedAvatar`、`GetAvatarFrame` 和背景类
方法属于当前可用但未在 Valve 公开 Web API reference 列出的 observed
PlayerService surface。

`SteamUser` 新增 `ResolveVanityURL` / `ResolveVanityURLRaw`。参数是 vanity token，
不是完整 Community URL；`url_type` 省略时使用 Valve 默认 individual，1/2/3 分别表示
individual、group 与 official game group。typed result 保留 Valve 的整数 `success` 字段。

`WishlistService` 覆盖：

- `GetWishlist`
- `GetWishlistItemCount`
- `GetWishlistItemsOnSale`

`GetWishlistItemsOnSale` 中的 `store_item` 使用 `json.RawMessage`，因为 Steam 商店 payload 很大且变化频繁。

## Raw Payload 策略

`steam-go` 使用三类建模策略：

- 稳定的官方 Web API payload 优先使用强类型结构体。
- 整体稳定但局部高波动的大字段，使用 `typed outer + json.RawMessage`。
- 高波动页面或客户端风格 payload，在结构稳定前优先保留 raw。

每个导出的 `json.RawMessage` 字段都应该说明为什么保持 raw。

## 凭证说明

- `key` 和 `access_token` 是不同凭证。
- 某些方法签名会显式要求 `key` 或 `accessToken`，这类凭证需要传给方法本身。
- 客户端级凭证适合作为默认配置，用于不要求调用方显式传凭证的方法。
- 日志中不要直接打印包含 `key` 或 `access_token` 的 URL，优先使用 `steam.RedactSensitiveURL(...)`。
- 记录可能包含 `Authorization`、`Cookie`、`Set-Cookie`、proxy 凭据或 Web API key header 的 headers 前，优先使用 `steam.RedactSensitiveHeaders(...)`。
- 日志、诊断或 report 中的自由文本可以使用 `steam.RedactSensitiveText(...)` 做 best-effort 脱敏。

## Addons

独立 addon 位于：

- `addons/openid`
- `addons/a2s`
- `addons/a2s/master`
- `addons/a2s/scanner`
- `addons/assets`
- `addons/markup`
- `addons/vdf`
- `addons/websession`
- `addons/freeclaim`

说明：

- `addons/websession.NewClientFromSteamClient(...)` 和 `addons/freeclaim.NewClientFromSteamClient(...)` 会复用根 SDK 的按分类 `WithTrafficPolicy(...)` 执行链。
- `addons/assets` 提供纯 URL 构造 helper、官方 Store item asset discovery，以及显式调用的商店媒体、玩家头像和已装备 Profile 资源发现、验证、读取和下载 helper；它不创建 client。
- 玩家头像只使用 official `ISteamUser/GetPlayerSummaries/v2` 返回的完整 URL，
  不根据 `avatarhash` 拼接。已装备 Profile 资源复用上文标注的 observed
  PlayerService surface，并且只消费 Steam 返回的 URL。
- `addons/vdf` 是对 `github.com/gofurry/vdf-go` 的轻量桥接；它只解析调用方显式提供的文本 VDF / KeyValues 输入，不自动扫描本机 Steam 安装目录。
- 旧的 addon `NewClient(...)` 构造器仍然保留，继续作为手动模式，依赖调用方提供的 `http.Client`、proxy、timeout、base URL 和 `CookieJar`。

## Proxy 和 Traffic Policy

根包提供代理、限流、重试、cookie jar、traffic class、请求控制和公开商店页策略基础能力。

`client.Web.Storefront.*` 默认使用 `TrafficClassPublicStorePage`，`client.Web.Community.*` 默认使用 `TrafficClassCommunityWeb`，`client.Web.Market.*` 默认使用 `TrafficClassMarketWeb`。

另外，`(*steam.Client).DoRawHTTPRequest(...)` 提供了一个面向 addon/raw HTTP 场景的公开入口，让非 typed 服务也能复用根 SDK 的按类别执行链。

Raw HTTP 只接受 absolute URL。不要把不可信的用户输入 URL 直接传给 `DoRawHTTPRequest(...)`；当 URL 来源不完全受控时，优先通过 `RawHTTPRequestOptions.HostPolicy`、`NewAllowedRawHTTPHostPolicy(...)`、`NewSuffixRawHTTPHostPolicy(...)`、`NewSteamRawHTTPHostPolicy()` 或 `NewSteamStaticRawHTTPHostPolicy()` 限制允许访问的 host。

`NewSteamStaticRawHTTPHostPolicy()` 会允许常见 Steam static/CDN host，包括 `addons/assets` 中 `assets.StaticCDNBaseURLs()` 返回的 shared CDN 前缀。

Retry 会识别请求方法：`GET`、`HEAD`、`OPTIONS` 默认可重试；`POST`、`PUT`、`PATCH`、`DELETE` 等非幂等方法只有在 SDK 方法或 `RawHTTPRequestOptions.Retryable` 显式 opt-in 后才会自动重试。

`WithTrafficCacheOptions(...)` 是兼容性加法，用于按 traffic class 配置 cache TTL、最大 entry 数和可选 GET cache miss singleflight。旧的 `TrafficCachePolicy{TTL: ...}` 仍保持默认容量语义。

`(*steam.Client).RuntimeStats()` 返回脱敏的只读 runtime snapshot，覆盖 cache、request control 和 proxy 运行状态计数；不包含 raw URL、query、header、body、cookie、token、API key 或 proxy 密码。

`WithRequestObserver(...)` 可以安装轻量 request observer。事件包含 traffic class、method、host、不带 raw query 的 path、status、error kind、attempts、cache hit、conditional hit、block detected 和 duration；不包含 header、body、API key、token、cookie、raw query 或 proxy 密码。conditional cache revalidation 返回 `304 Not Modified` 时也会上报事件，并设置 `CacheHit=true`、`ConditionalHit=true`。

## 示例

- 普通示例：`examples/`
- 真实外部 API smoke：`examples/live/`
- addon 手动示例：`go run ./examples/openid`
- addon 手动示例：`go run ./examples/websession`
- addon 手动示例：`go run ./examples/assets -app-ids 550,107100`
- Storefront 规范化示例：`go run ./examples/storefrontnormalization`
- player assets live 示例：`go run ./examples/live/playerassets -verify`
- addon 手动示例：`go run ./examples/vdf -file ./steamapps/appmanifest_730.acf -key AppState`
- addon 手动示例：`go run ./examples/freeclaim`
- live smoke 示例：`go run ./examples/live/gameserversservice`
- 请求观测示例：`go run ./examples/observer`

`examples/live/` 需要真实凭证，不属于离线示例。
