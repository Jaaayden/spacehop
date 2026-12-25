<p align="center">
  <img src="assets/icon-128.png" width="96" alt="SpaceHop 图标">
</p>

<h1 align="center">SpaceHop</h1>

<p align="center">
  按住空格，再按一个键，事情就办了。<br>
  给 Windows 的轻量级单文件按键启动器。
</p>

<p align="center">
  <a href="https://github.com/Jaaayden/spacehop/releases/latest"><img src="https://img.shields.io/github/v/release/Jaaayden/spacehop?style=flat-square&color=84CC16&label=release" alt="最新版本"></a>
  <a href="https://github.com/Jaaayden/spacehop/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/Jaaayden/spacehop/ci.yml?branch=main&style=flat-square&label=CI" alt="CI 状态"></a>
  <a href="#安装"><img src="https://img.shields.io/badge/platform-Windows%2010%20%7C%2011%20(x64%20%7C%20ARM64)-0078D4?style=flat-square" alt="支持平台：Windows 10 / 11（x64 / ARM64）"></a>
  <a href="#致谢"><img src="https://img.shields.io/badge/Go-1.22%2B%20(stdlib%20only)-00ADD8?style=flat-square" alt="Go 1.22+ 仅标准库"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/License-MITNC--1.1-red.svg?style=flat-square" alt="许可证：MITNC-1.1"></a>
</p>

<p align="center">
  <a href="./README.md">English</a> | <b>简体中文</b>
</p>

<p align="center">
  <a href="#安装">安装</a> ·
  <a href="#快速上手">快速上手</a> ·
  <a href="#功能特性">功能特性</a> ·
  <a href="#隐私安全与更新">隐私与更新</a> ·
  <a href="#命令行">命令行</a> ·
  <a href="#参与贡献">参与贡献</a> ·
  <a href="#许可证">许可证</a>
</p>

<p align="center">
  <img src="assets/settings.png" width="760" alt="SpaceHop 中文浅色主题设置窗口，展示可交互键盘图与快捷键列表">
  <br>
  <em>设置窗口（浅色主题，中文）：可交互键盘图、多引导键切换与可搜索快捷键列表。</em>
</p>

`空格 › N` 打开记事本，`空格 › F › D` 打开下载文件夹，`空格 › W › H` 把窗口放到左半屏。
轻点空格照常打字，按住才是快捷键，SpaceHop 自动区分两者。

## 为什么选 SpaceHop

- **小巧独立**：单个 exe 不到 5 MB（x64 约 4.6 MB、ARM64 约 4.2 MB；CI 硬限制 `< 10 MB`）。不用安装、不要管理员权限、不依赖运行时，且零第三方 Go 依赖。
- **快而安静**：底层键盘钩子处理一次按键通常不到 1 毫秒；开始菜单 `.lnk` 快捷方式直接解析而不走 shell；空闲时不轮询。
- **原生界面**：界面由程序自己绘制，不含 WebView 或任何网页技术；支持中文 / English、深色 / 浅色 / 跟随系统。
- **不妨碍打字**：轻点照常输入，快速连击自动放行，未绑定键原样输入；全屏游戏和指定程序里自动停用。
- **干净透明**：不记录输入内容；配置是一份可读可改、支持热重载与自动备份的 JSON；唯一联网行为是可关闭的每日检查更新。

| 规格项 | 数值 | 说明 |
| --- | --- | --- |
| 当前版本 | `0.3.3` | 唯一来源 [`VERSION`](./VERSION)；变更见 [`CHANGELOG.md`](./CHANGELOG.md) |
| 支持架构 | Windows 10 / 11（`amd64`、`arm64`） | `CGO_ENABLED=0` 构建 |
| 程序体积 | 约 4.6 MB（`amd64`）、约 4.2 MB（`arm64`） | 本地构建参考；CI 强制单文件 `< 10 MB` |
| 外部依赖 | 无（Go 1.22+ 标准库 + Win32 API） | 使用系统 WinHTTP 与精简 SHA-256 控制体积 |
| `.lnk` 启动提速 | 380–480 ms → 100–180 ms | 测试 VM 中按键到窗口打开耗时（见 [`CHANGELOG.md`](./CHANGELOG.md) v0.2.2） |
| 活动记录 | 仅内存保留（最近 300 条） | 不落盘、不记录输入文本内容 |

## 安装

| 平台 | 文件 | 说明 |
| --- | --- | --- |
| Windows 10 / 11（x64） | `SpaceHop-amd64.exe` | 常规 Intel / AMD 电脑 |
| Windows 10 / 11（ARM64） | `SpaceHop-arm64.exe` | Windows on ARM 设备 |
| 校验文件 | `SHA256SUMS.txt` | 随每个 GitHub Release 一并发布 |

1. 从 [Releases][releases-latest] 下载 `SpaceHop-amd64.exe`（ARM 设备下载 `SpaceHop-arm64.exe`）。
2. 放到一个固定且可写的目录（如需应用内更新，请勿放在 `Program Files`），双击运行。托盘会出现图标，首次运行会打开设置窗口。
3. 可选：如需开机自启，前往 **设置 › 通用 › 开机自动启动**。

> [!NOTE]
> SpaceHop 无需安装，也不需要管理员权限。由于 exe 没有代码签名，首次运行时 Windows SmartScreen 可能弹出提示，点击 **更多信息 › 仍要运行** 即可。

## 快速上手

<table>
  <tr>
    <td valign="top" width="275">
      <p align="center">
        <img src="assets/hint.png" width="250" alt="SpaceHop 深色主题提示窗，列出按住空格后可用的快捷键">
        <br>
        <em>提示窗预览（深色主题，中英文示例条目）。</em>
      </p>
    </td>
    <td valign="top">
      <p>按住空格约半秒，提示窗会列出当前能按的键。自带的几条可以直接试：</p>
      <table>
        <thead>
          <tr><th>按键</th><th>动作</th></tr>
        </thead>
        <tbody>
          <tr><td><code>空格 › E</code></td><td>打开资源管理器</td></tr>
          <tr><td><code>空格 › N</code></td><td>打开或切换到记事本</td></tr>
          <tr><td><code>空格 › F › D</code></td><td>打开下载文件夹</td></tr>
          <tr><td><code>空格 › F › H</code></td><td>打开个人文件夹</td></tr>
          <tr><td><code>空格 › W › H / L / K / J</code></td><td>窗口左半屏 / 右半屏 / 最大化 / 居中（可连按）</td></tr>
          <tr><td><code>空格 › Tab</code></td><td>切换到上一个窗口</td></tr>
          <tr><td><code>空格 › ,</code></td><td>打开设置</td></tr>
        </tbody>
      </table>
      <p>提示窗出现时：<code>Esc</code> 取消，<code>Backspace</code> 返回上一级，<code>/</code> 搜索全部快捷键。想新建或修改快捷键，在设置窗口里点键盘图上的任意一个键即可。</p>
    </td>
  </tr>
</table>

## 功能特性

**不妨碍打字**

- 轻点空格照常输入；快速打字时下一个键压在空格上不会误触发
- 按了没有绑定的键，两个键都照常输入
- `Shift / Ctrl / Alt / Win + 空格` 不受影响；按住空格拖动鼠标（平移画布）照常可用
- 全屏游戏里自动停用，也可以指定在哪些程序里完全停用

**快捷键**

- 一个键，或最多 8 个键的序列；不松开引导键可以连续运行多个
- 每条可以限定只在某些程序里生效，或排除某些程序
- 前缀动作：`空格 › G` 运行一个动作，同时 `空格 › G › H` 仍然可用
- 运行之后可以回到顶层、停在这一层（连按）或结束
- 保存时提示冲突：相同按键且范围重叠，或被更短的快捷键挡住

<details>
<summary><b>引导键</b>：空格只是默认值，四种方式可以并存</summary>

| 方式 | 例子 | 说明 |
| --- | --- | --- |
| 按住 · 保留轻点 | 空格、字母键 | 轻点照常输入，按住才触发 |
| 按住 · 专用键 | CapsLock、F12 | 按下立即就绪，不再有原来的功能 |
| 轻按 · 组合键 | Alt+S | 按一下松开，再依次按触发键 |
| 轻按 · 单个修饰键 | 右 Ctrl | 单独按一下再按触发键；也可以不带触发键直接运行 |

</details>

<details>
<summary><b>动作</b>：十二种</summary>

| 动作 | 说明 |
| --- | --- |
| 打开程序 | 没开就启动，开了就切过去；已在最前时切到它的下一个窗口、最小化、切回上一个程序或另开一份；可带启动参数；可让几个程序用同一个键轮换 |
| 打开网址 | 默认浏览器或指定的浏览器 |
| 文件 / 文件夹 | 可指定用哪个程序打开 |
| 运行文件 | 脚本、批处理、可执行文件，可带参数 |
| 运行命令 | `cmd` 或 PowerShell，可以不显示窗口 |
| 模拟按键 | 任意组合键；按住触发键会连续重复 |
| 插入文本 | 逐字键入，或经剪贴板粘贴后恢复剪贴板；支持 `{{cursor}}`、`{{clipboard}}`、`{{date}}`、`{{time}}` |
| 菜单命令 | 运行当前窗口菜单栏里的某一项，如 `文件->另存为...` |
| 窗口 | 半屏、三分之一、四分之一、最大化、居中、还原、最小化、移到下一个显示器、关闭、自定义位置；切换到上一个或同一程序的窗口 |
| 输入法 | 切换到指定语言的输入法，或下一个 |
| 通知 | 弹一条托盘通知，点击可以打开网址 |
| 系统 | 锁定、睡眠、关闭显示器、显示桌面、打开设置、暂停 / 恢复 SpaceHop |

</details>

<details>
<summary><b>提示窗与管理</b></summary>

- 提示窗：现代 / 经典两种样式，深色 / 浅色或跟随系统；位置可拖到屏幕任意处；出现前的等待时间可调，也可以关掉；用熟了的快捷键（运行 20 次以上）显示得淡一些
- 导出、导入快捷键（合并或替换，重复项可跳过或覆盖），也可以经剪贴板复制粘贴
- 每次保存自动备份，可以在 **设置 › 通用** 里一键恢复
- 活动记录：查看每一次按键是怎么判定的（仅存内存，不记输入内容）

</details>

## 隐私、安全与更新

### 本地数据落盘

SpaceHop 的所有用户数据都保存在 `%APPDATA%\SpaceHop\`（可通过环境变量 `SPACEHOP_DIR` 覆盖）：

| 文件 / 目录 | 用途 |
| --- | --- |
| `config.json` | 明文 JSON 配置。直接编辑并保存即可自动热重载；若内容有误会提示并继续保留原来的有效配置 |
| `config.json.bak` | 上一次保存前的配置版本 |
| `backups\` | 带时间戳的自动备份（间隔至少 10 分钟写入一份，保留最近 30 份） |
| `stats.json` | 每条快捷键的运行次数（仅保留仍存在的 binding ID），用于淡化常用项和“关于”页统计 |
| `update.json` | 更新状态记录（上次检查时间、已知最新版本、已通知版本） |
| `spacehop.log` | 运行日志（超过 1 MB 自动轮转为 `spacehop.log.old`） |
| `welcomed` | 空标记文件，记录是否已在首次运行时自动打开过设置窗口 |

**活动记录（Activity）** 绝不落盘，仅在内存中保留最近 300 条按键判定结果，且不记录输入文本内容。

### 联网范围与遥测

- **零遥测**：不上传任何统计、崩溃日志、按键内容或配置文件。
- **唯一联网请求**：仅正式发布版本（`vX.Y.Z`）会大约每天检查一次 GitHub 最新版本（定时器每 6 小时检查一次，仅当距上次检查满 20 小时且无新版本记录时才真正请求）。
- **WinHTTP 与域名白名单**：通过系统 WinHTTP 发起普通 HTTPS `GET` 请求，沿用系统证书与代理（优先读取 `HTTPS_PROXY` / `ALL_PROXY` 环境变量，其次 Windows Internet Settings）。仅允许访问 `github.com`、`api.github.com` 和 `*.githubusercontent.com`（最多 5 次重定向，每跳均校验域名）。
- **随时关闭**：可在 **设置 › 关于 › 自动检查更新** 中关闭（对应 `config.json` 中的 `"noUpdateCheck": true`）。

### 校验、SmartScreen 与更新安全边界

发现新版本时，SpaceHop 只弹出通知并在托盘菜单增加 **更新** 入口；未经你点击，不会自行下载、替换或重启：

1. 从 Release 下载对应架构的 `.exe`（上限 64 MB）和 `SHA256SUMS.txt`。
2. 校验 SHA-256 摘要并检查 Windows PE `MZ` 文件头；任意一步失败立即删除临时文件。
3. 替换前以 `--probe` 试运行新程序（15 秒超时），确认在本机可正常启动。
4. 将当前 exe 重命名为 `.old`，换入新版本并以 `--after-update <pid>` 拉起新进程；若新版本启动失败则自动回滚为 `.old`，稳定运行后自动清理 `.old` / `.bad` / `.new`。

- **不可写目录降级**：若程序位于无写入权限的目录（例如 `Program Files`），SpaceHop 会提示权限错误、不会强行改动文件，并提供 Release 下载页链接供手动更新。
- **SmartScreen 与签名边界**：可执行文件未进行代码签名，首次运行可能出现 SmartScreen 提示。`SHA256SUMS.txt` 能防范下载损坏或传输篡改，但无法替代代码签名或防范发布源本身被入侵。

## 命令行

SpaceHop 运行时，再次运行它并带上参数即可从脚本、启动器或 AI Agent 控制它。命令通过单实例互斥体（`Local\SpaceHop.Instance`）与 `WM_COPYDATA` 转发给正在运行的实例；若当前没有实例运行，只有无参数启动或 `--settings` 会拉起程序。

| 参数 | 作用 |
| --- | --- |
| `--settings` | 打开设置窗口 |
| `--toggle` | 暂停 / 恢复 SpaceHop（也有 `--enable`、`--disable`） |
| `--run "<名称或 id>"` | 运行一条快捷键的动作，按名称或 id |
| `--reload` | 立即重新读取 `config.json` |
| `--update` | 检查更新，有新版就安装 |
| `--quit` | 退出正在运行的实例 |

**脚本 / AI 自动化示例（PowerShell）：**

```powershell
# 直接编辑 %APPDATA%\SpaceHop\config.json（纯 JSON）后触发重载
.\SpaceHop-amd64.exe --reload

# 按名称运行快捷键、切换启停或触发更新检查
.\SpaceHop-amd64.exe --run "记事本"
.\SpaceHop-amd64.exe --toggle
.\SpaceHop-amd64.exe --update
```

> [!TIP]
> 在做自动化测试或实验时，可通过环境变量 `SPACEHOP_DIR` 指定独立的配置目录，避免影响你日常使用的 `%APPDATA%\SpaceHop\config.json`。

## 已知限制与排错

<details>
<summary><b>常见限制与处理方式</b></summary>

| 现象 / 限制 | 原因与方案 |
| --- | --- |
| 当前窗口为管理员程序时不生效 | Windows 的 UIPI 机制限制非提权钩子向管理员窗口发键；如需在管理员窗口使用，把 SpaceHop 也以管理员身份运行即可。 |
| 菜单命令对部分应用无效 | 仅支持带标准 Win32 菜单栏的程序。浏览器、Office、VS Code 等自绘界面请改用 **模拟按键**。 |
| 同语言下无法指定特定输入法 | Windows API 只支持按语言切换输入法；同一语言装了多个输入法时无法直接指定其中一个。 |
| 提示窗 `/` 搜索无法输入中文 | 搜索直接按键盘字母匹配名称、按键和路径，不走输入法；中文条目请用按键或路径关键词搜索。 |
| 设置窗口的键盘导航与读屏支持 | 目前除输入框和按键录制外仅支持鼠标操作，暂不支持屏幕阅读器。 |
| 手改 `config.json` 未生效或报错 | 重载时会先校验格式；若内容有误会弹出提示并继续保留原配置，可修复 JSON 或从 `config.json.bak` / `backups\` 恢复。 |
| 应用内更新提示无写入权限 | 程序放在了不可写目录（如 `Program Files`）；将其移至用户可写目录，或前往 [Releases][releases-latest] 手动下载替换。 |

</details>

## 从源码构建

<details>
<summary><b>构建、自检与目录结构</b>（Go 1.22+，支持 macOS / Linux / Windows 交叉编译）</summary>

不需要任何外部工具或第三方 Go 模块：

```sh
./build.sh
```

产物与 `SHA256SUMS.txt` 会输出到 `dist/`。版本号统一从 [`VERSION`](./VERSION) 读取（也可传参指定：`./build.sh 1.2.3`）。图标与 Windows 资源由仓库内的纯 Go 工具 `tools/mkicon`、`tools/mkres` 生成。

| 目录 | 内容 | 需要 Windows |
| --- | --- | --- |
| `internal/engine` | 按键判定：轻点还是按住、序列、搜索 | 否 |
| `internal/ui`、`internal/raster` | 设置窗口的全部界面逻辑与软件绘制 | 否 |
| `internal/config`、`internal/update`、`internal/lnk`、`internal/i18n` | 配置、备份、更新器、`.lnk` 解析与多语言 | 否 |
| `internal/win` | 键盘/鼠标钩子、提示窗、托盘、WinHTTP 与动作 | 是 |

```sh
go test ./...                               # 逻辑、界面、绘制、更新器与配置测试
dist\SpaceHop-amd64.exe --selftest out      # 在 Windows 上真实运行的自检
dist\SpaceHop-amd64.exe --selftest out ui   # 只检查设置窗口，不发送任何按键
```

自检会真实按键并核对放行逻辑，截取提示窗和设置窗口各页，对记事本执行各类动作，并测量键盘钩子和重绘耗时。[CI][ci-workflow] 会在每次提交时构建双架构并在 Windows 上运行自检。在 Mac 上开发时，`tools/vm.sh` 可通过 Parallels 虚拟机运行同一套自检。

</details>

## 参与贡献

欢迎通过 Issue 反馈 Bug 或提出建议；也欢迎提交 PR，较大改动建议先开 Issue 讨论方案。

提交 PR 前，请先运行与 [CI][ci-workflow] 一致的本地检查：

```sh
test -z "$(gofmt -l .)"
go vet ./... && GOOS=windows GOARCH=amd64 go vet ./... && GOOS=windows GOARCH=arm64 go vet ./...
go test ./...
```

**安全反馈**：如发现潜在安全问题（如更新校验、钩子行为或命令执行漏洞），请勿在公开 Issue 披露；若仓库已启用 GitHub Security Advisories，请通过该渠道私密报告，或私下联系维护者。

## 致谢

- **交互灵感**：按住空格作引导键的交互来自 macOS 上的 [SpaceLauncher](https://spacelauncherapp.com/)。SpaceHop 是独立编写的 Windows 程序，与它没有关联。
- **依赖情况**：零第三方 Go 依赖（[`go.mod`](./go.mod) 仅声明 `go 1.22`），完全基于 Go 标准库、Windows 原生 API（含 WinHTTP），以及仓库内的纯 Go 资源工具（`tools/mkicon`、`tools/mkres`）与精简 SHA-256 实现（`internal/update/sha256.go`）。

## 许可证

本项目采用 [**MIT + No Capture License（`MITNC-1.1`）**](./LICENSE)（`SPDX-License-Identifier: LicenseRef-MITNC-1.1`，源码可见协议，非 OSI 认证开源协议）。除被排除方外，个人与商业用户均可自由使用、复制、修改、分发和商用，只需保留版权声明、完整许可条款与第 2 条；在公开作品上训练通用模型同时实施不对称科研限制或 VIP 门控的 AI 实验室及其抓取/训练用途不在授权范围内。软件按“原样”提供，不附带任何担保。

[releases-latest]: https://github.com/Jaaayden/spacehop/releases/latest
[ci-workflow]: https://github.com/Jaaayden/spacehop/actions/workflows/ci.yml
