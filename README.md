# 签名证书管理器（Keystore Manager）

基于 **Go + Wails v2 + JDK keytool + SQLite** 的 Android 签名证书生成与管理桌面工具（Windows）。
可以调用 JDK 的 `keytool` 生成新的自签名证书、纳管已有的 `.jks / .keystore` 文件，并把每个证书实际的
`<文件名>.jks` 与 `keystore.properties` 输出到 `data` 目录下指定的子目录，方便 Android 工程直接读取打包。

## 功能

- **新建证书**：填写证书名称、数据目录（`data` 下的目录名）、JKS 文件名、别名、密码、密钥参数（RSA / EC 与长度）、有效期、密钥库类型（PKCS12 / JKS）和 DN 主题，调用 `keytool -genkeypair` 生成。
  - 输入数据目录后自动带出 `JKS 文件名`（`<数据目录>-release`）与 `别名`，并实时预览将生成的两个文件路径。
  - 生成后再次调用 `keytool -list -v` 回读真实指纹、序列号与有效期并入库。
- **导入已有证书**：选择已有的 jks/keystore 文件，读取条目并复制为 `data/<数据目录>/keystore/<文件名>.jks`，生成对应的 `keystore.properties`，登记密码与指纹；原始文件不会被修改或移动。
- **证书详情**：JKS 与 properties 文件路径（可复制）、`keystore.properties` 内容预览（可复制 / 重写）、别名、密钥库类型、密钥算法与签名算法、生效/到期时间、剩余天数、证书版本、序列号、Subject / Issuer、SHA-256 与 SHA-1 指纹、存储密码 / 密钥密码（默认遮罩，可显示、复制）。
- **管理操作**：搜索（名称 / 数据目录 / 别名 / SHA-256）、按状态筛选（全部 / 有效 / 即将过期 / 已过期 / 文件缺失）、重新校验（重新跑 keytool 刷新记录）、重写 properties、打开所在目录（资源管理器）、删除证书（可选是否同时删除磁盘上的 jks 与 properties）。
- **设置**：查看 keytool 当前路径与版本；可指定自定义 keytool（exe、所在 `bin` 目录或 JDK 根目录，保存前会实际校验），或恢复自动检测；显示数据目录与数据库位置。
- **概览统计**：证书总数、有效、即将过期（≤ 90 天）、已过期、文件缺失。

## 技术栈

| 层 | 选型 |
| --- | --- |
| 桌面壳 | [Wails v2.12](https://wails.io)（WebView2） |
| 后端 | Go 1.24，`internal/keytool` / `internal/store` / `internal/manager` 三层 |
| 证书引擎 | JDK `keytool`（已用 JDK 27 / keytool 27.0.1.0.3 验证） |
| 存储 | SQLite，纯 Go 驱动 `modernc.org/sqlite`（不需要 CGO / gcc） |
| 前端 | 原生 HTML + CSS + JS（无构建步骤，`//go:embed frontend/src` 打进 exe） |

## 目录结构

```
your-app-keystore/
├── main.go                     # Wails 入口：窗口、embed 前端、绑定 App
├── app.go                      # 暴露给前端的绑定方法 + 数据目录解析
├── wails.json                  # Wails 配置（outputfilename = KeystoreManager）
├── go.mod / go.sum
├── build/
│   ├── appicon.png             # 应用图标源（512×512）
│   ├── windows/                # icon.ico / info.json / manifest（wails build 生成）
│   └── bin/
│       ├── KeystoreManager.exe # 构建产物
│       └── data/               # 数据目录：固定跟随 exe，位于 <exe 目录>/data
│           ├── keystore.db     # SQLite 数据库
│           ├── youraccountbook/    # 已登记的「只为你记账」证书
│           └── yourfilesystem/     # 已登记的「只为你管理」证书
├── frontend/
│   ├── src/                    # index.html / main.css / main.js（界面源码，直接 embed）
│   └── wailsjs/                # wails build 生成的 JS 绑定
├── internal/
│   ├── keytool/                # Locate / Version / Generate / Inspect + -list -v 输出解析
│   ├── store/                  # SQLite：certificates / settings 两张表
│   └── manager/                # 业务层：校验、生成、导入、刷新、重写、删除、概览
├── youraccountbook/            # 历史原始文件（保持不变，仅作为导入来源）
└── yourfilesystem/
```

## data 目录布局

数据目录**固定为可执行文件（exe）所在目录下的 `data`**，例如 `build\bin\KeystoreManager.exe` 对应 `build\bin\data\`。
该位置不可修改：没有环境变量或设置项可以改动它，界面「设置 → 存储位置」仅展示路径。拷贝 exe 到其他目录时，把同级的 `data` 文件夹一起带走即可。

每张证书在 `data` 下占用一个以「数据目录」（即 `projectKey`，如 `youraccountbook`）命名的子目录：

```
<exe 所在目录>/
├── KeystoreManager.exe
└── data/
    ├── keystore.db                     # SQLite：证书登记信息 + keytool 路径设置
    └── <数据目录>/
        ├── keystore/
        │   └── <文件名>.jks             # 实际密钥库文件（PKCS12 内容也统一用 .jks 命名）
        └── keystore.properties         # Android 构建读取的配置
```

`keystore.properties` 固定 4 行、LF 换行，与 Android 工程 `keystore.properties` 约定一致（`storeFile` 相对工程根）：

```properties
storeFile=keystore/<文件名>.jks
storePassword=<存储密码>
keyAlias=<别名>
keyPassword=<密钥密码>
```

当前 `data/` 中已登记两条记录（由历史工程导入）：

| id | 名称 | 数据目录 | JKS 文件 | 别名 |
| --- | --- | --- | --- | --- |
| 1 | 只为你记账 | `youraccountbook` | `youraccountbook/keystore/accountbook-release.jks` | `accountbook` |
| 2 | 只为你管理 | `yourfilesystem` | `yourfilesystem/keystore/ofy-release.jks` | `ofy` |

## keytool 查找顺序

1. 「设置」中保存的自定义路径（可填 `keytool.exe`、其所在 `bin` 目录或 JDK 根目录）；
2. 环境变量 `KEYTOOL_PATH`；
3. 环境变量 `JAVA_HOME`（自动拼 `bin/keytool.exe`）；
4. 系统 `PATH`。

调用 `keytool -list -v` 时统一附加 `-J-Duser.language=en -J-Duser.country=US -J-Duser.timezone=UTC -J-Dstdout.encoding=UTF-8 -J-Dstderr.encoding=UTF-8`，保证输出为可解析的英文 UTC 文本；对 GBK 等本地编码输出也有兜底解码。常见错误（密码错误、别名不存在、密码少于 6 位、PKCS12 密码不一致等）会翻译为中文提示。

## 数据存储位置（固定，不可修改）

`app.go` 的 `resolveDataDir()` 只做一件事：取 `os.Executable()` 所在目录，拼接 `data`，即 `<exe 所在目录>/data`。
不读取环境变量、不向上查找项目根，也不提供修改入口（`KEYSTORE_DATA_DIR` 已移除）。

- 运行 `build\bin\KeystoreManager.exe` → 数据在 `build\bin\data\`；
- 若 `data` 目录不存在，首次启动会自动创建目录与 `keystore.db`；
- 界面「设置 → 存储位置」只读展示当前数据目录与数据库文件路径，并提供「打开」按钮。

## 校验与状态规则

- 数据目录（`projectKey`）、文件主干、别名：`^[A-Za-z0-9][A-Za-z0-9._-]{0,39}$`，且不能是 Windows 保留名（CON / PRN / AUX / NUL / COM1-9 / LPT1-9）。
- 密码：6~64 位可见 ASCII，禁止 `= : # ! \ " '`（避免破坏 properties 解析）。
- DN：CN 必填；C 为两位字母；DN 值禁止 `, = + " \ < > ; #`。
- 密钥算法：RSA 2048 / 3072 / 4096，EC 256 / 384 / 521；有效期 1 ~ 36500 天。
- PKCS12 密钥库要求 `storePassword` 与 `keyPassword` 一致（JKS 可不同）；文件统一以 `.jks` 命名。
- 状态：`文件缺失` 优先（jks 不存在）；`daysLeft < 0` 为已过期；`0 ≤ daysLeft ≤ 90` 为即将过期；否则有效。
- 生成失败会清理已写出的文件与空目录；删除磁盘文件时通过 `safePath` 校验目标必须位于 `data` 目录内。

## 构建与运行

环境要求：Go 1.24+、Wails CLI v2（`go install github.com/wailsapp/wails/v2/cmd/wails@latest`）、已安装 JDK（WebView2 Runtime 通常系统自带）。

```powershell
# 若 go / wails 未在默认 PATH 中，先加入
$env:PATH = "D:\software\go\bin;$env:USERPROFILE\go\bin;$env:PATH"
$env:GOPROXY = "https://goproxy.cn,direct"

cd D:\project2027\your-app-keystore
go vet ./...
go test ./... -count=1        # keytool 解析单测 + manager 集成测试（真实调用 keytool）
wails build                   # 产物：build\bin\KeystoreManager.exe
```

直接运行 `build\bin\KeystoreManager.exe` 即可（前端已内嵌，无外部资源依赖）。首次启动若 `data/` 不存在会自动创建目录与 `keystore.db`。

> 说明：Wails v2.12 的 `windows.Options` 已没有 `Centred` 字段，`main.go` 中不要使用，否则 `go vet` / 构建会报错。

## 界面速览

- **左侧边栏**：品牌区、证书筛选（全部 / 有效 / 即将过期 / 已过期 / 文件缺失，带计数）、数据目录提示、「打开数据目录」「设置」、底部 keytool 就绪状态。
- **主区域**：5 个可点击统计卡（点击即按该状态筛选）、搜索框、数据目录 chip、证书卡片列表（名称、状态、数据目录 tag、别名、算法、到期日与剩余天数、SHA-256 简写、复制 properties / 打开目录 / 详情）。
- **详情抽屉**：状态横幅、JKS 与 properties 文件行、`keystore.properties` 代码块（复制 / 重写）、证书信息网格、密码凭据（显示 / 复制）、底部「重新校验」「打开所在目录」「删除证书」。
- **弹窗**：新建证书、导入已有证书、设置、删除确认；`Esc` 关闭弹窗/抽屉。

## 已知说明

- 导入 PKCS12 密钥库时强制 `keyPassword = storePassword`；导入 JKS 时可分别指定。
- 导入时会自动从证书 Owner 解析 DN、从公钥描述解析算法与位数、按有效期区间计算天数；`数据目录` 留空时由文件名推导（去掉 `-release` / `_release` / `-debug` / `-sign` 等后缀）。
- 当前不支持在界面中直接「改名」已登记证书，如需改名可重新导入。
- `build\bin\data\` 是运行时数据目录（固定跟随 exe）；项目根的 `youraccountbook/`、`yourfilesystem/` 是历史原始文件，仅作为导入来源，工具不会去改动它们。