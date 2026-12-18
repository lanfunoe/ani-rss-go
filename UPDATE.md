# v0.1.0

### 同步 ani-rss 4.0.7

同步上游 `v4.0.7` 的功能与界面改动，**不含插件系统**（下载器、通知、WebUI 插件及插件市场）。

---

### 功能与体验优化

- **代理支持 SOCKS**：代理设置可选 HTTP 或 SOCKS（SOCKS5）类型，代理服务器配置界面重新设计。代理测试按所填配置的分流域名决定是否走代理。
- **通知渠道拖动排序**：通知渠道支持拖动（含触控）排序，执行顺序随排序自动关联。
- **文件名按 UTF-8 字节截断**：`maxFileNameBytes` 取代 `maxFileNameLength`，默认 `240` 字节，不含扩展名，`0` 表示不限。按多字节字符边界截断并去除尾部空白，剧场版同样生效。
- **启动更快**：启动时只读取本地已缓存的封面，缺失的封面在后台补齐。
- **备份**：启动时不再备份，每日定时备份仅在开启「自动备份」时执行，导入备份前先备份当前设置。备份文件名精确到秒（`yyyyMMddHHmmss.zip`），过期清理同时识别 `yyyy-MM-dd.zip`。
- **关于页与程序更新独立加载**：本地版本与构建信息直接读取，GitHub 查询失败时仍能查看当前版本。重启或更新后，页面等待新进程就绪再自动刷新。
- **程序更新改为手动安装**：移除每天 06:00 的程序自动更新任务和设置项，可在设置的「关于」页检查并安装更新。下载时按百分比记录进度，检查、下载、校验和替换期间只接受一次更新操作。
- **移除上传第三方 WebUI**：自定义前端改用 `-web` 参数或 `WEB_DIR` 环境变量指定目录。
- **在线主题排序**：主题列表支持按默认顺序或名称排序。
- **界面细节**：更换默认番剧封面并压缩 AniBT 图标；优化海报墙封面样式，统一移动端圆角，修复列表模式超长标题溢出与骨架屏挤压变形；修复播放列表弹窗底部多余留白；优化订阅页移动端筛选栏；下载器密码栏提示「密码 / Token」。
- **精简前端构建**：移除 `terser` 依赖。

---

### 接口变动与迁移说明

除 `/api/ping` 外，以下接口均使用 `POST`，需要通过鉴权，无需请求体。响应继续使用 `Result` 结构，业务状态看 `code`，提示看 `message`，返回数据看 `data`。

| 操作 | 原接口或字段 | 当前接口与响应 |
| --- | --- | --- |
| 查看关于信息 | `/api/about` 同时返回本地版本和在线更新信息，`gitInfo` 来自 `/api/config` | `/api/about` 的 `data` 包含 `version` 和 `gitInfo`。`gitInfo` 包含 `branch`、`shortCommitId`、`commitId`。`/api/config` 仍返回 `version`，已移除 `gitInfo`。 |
| 检查程序更新 | 从 `/api/about` 读取 `latest`、`update` 等字段 | `/api/checkUpdate` 的 `data` 返回 `UpdateInfo`，包含 `latest`、`update`、`markdownBody`、`date`、`downloadUrl`、`sha256`、`size` 和 `formatSize`。 |
| 定时更新程序 | 通过 `/api/config` 的 `autoUpdate` 控制 | 已移除任务及 `autoUpdate` 字段。 |
| 执行程序更新 | `/api/update` | 路径和入参沿用原接口。服务端重新检查版本，下载并校验发布文件后替换程序，约 3 秒后原地重启。 |
| 重启服务 | `/api/stop?status=0` | `/api/service/restart`，响应消息为「正在重启」。进程约 3 秒后以退出码 `0` 退出，由启动器接管重启。 |
| 停止服务 | `/api/stop?status=1` | `/api/service/stop`，响应消息为「正在关闭」。进程约 3 秒后以退出码 `1` 退出。 |
| 存活测试 | `/api/ping` 的 `data` 为空 | `/api/ping` 的 `data` 为当前进程实例 ID，重启后变化。 |
| 上传 WebUI | `/api/webui/upload`、`/api/webui/delete`、`/api/webui/getUpdate`、`/api/webui/update` | 已删除。 |
| 代理与文件名设置 | `/api/config` 的 `maxFileNameLength` | 新增 `proxyType`（`HTTP` 或 `SOCKS`，默认 `HTTP`）。`maxFileNameLength` 由 `maxFileNameBytes` 取代，旧值不迁移。 |

#### 调用方迁移

1. 分开请求关于信息与在线更新。版本号和构建信息从 `/api/about` 读取，更新提示、发布说明和附件信息从 `/api/checkUpdate` 读取。检查失败时应显示失败并允许重试。
2. 调用 `/api/update` 后同时检查 `code` 和 `message`。已有更新任务、无可用更新或下载校验失败时仍返回 `code: 200`，但 `message` 以「更新失败」开头，收到这类响应时应直接结束等待。成功响应表示文件已下载校验并替换，客户端可以通过 `/api/ping` 的 `data` 是否变为新的进程实例 ID 来确认重启完成。
3. 把旧版控制请求替换为 `/api/service/restart` 或 `/api/service/stop`，去掉 `status` 参数。仅重启和成功启动更新时才等待新进程，停止操作只需显示服务端的确认消息。
