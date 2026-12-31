# LearnMind V1.0

LearnMind 是一款 **AI 辅助自学平台**。上传自己的教材或笔记，AI 会根据原文生成课程草稿。确认课程后，输入每天能投入的时间，就能得到一份按天安排的学习计划。

阅读时，选中不懂的段落就能提问，点开引用可回到原文核对。学完一节后，用测验检查理解程度，再按错题提示回读相关段落。

[使用路径](#使用路径) · [在本机试用](#在本机试用) · [模型配置](#选择模型服务商) · [用量与费用](#查看模型用量) · [从源码构建](#从源码构建)

![学习首页与今日任务](docs/public/screenshots/home.png)

## 使用路径

第一次使用时，先[启动应用](#在本机试用)，用邮箱验证码注册并登录。以下以每天花 30 分钟自学一章概率论为例。

### 1. 连接生成模型

点击左下角用户菜单，打开**模型配置**。选择生成模型、服务商和模型 ID，核对地址并填写凭据，点击**验证并启用**。只想先读资料，可以跳过这一步。

![设置弹窗](docs/public/screenshots/settings-models.png)

![服务商列表](docs/public/screenshots/provider-menu.png)

### 2. 上传教材

进入**学习资料**，创建并打开资料库，上传教材。文档显示“已就绪”后，点击**创建课程**。

![文档列表](docs/public/screenshots/library.png)

![文档筛选](docs/public/screenshots/library-menu.png)

支持文本型 PDF、DOCX、Markdown 和 TXT。单个文件上限 25 MB，每个帐号合计 512 MB。扫描件请先做文字识别。

### 3. 确认课程，制定计划

按标题或段落选取“条件概率”一章，生成课程草稿。在**我的课程**核对章节、知识点和原文依据，确认后选择**制定计划**。输入每天 30 分钟，预览安排并确认。

回到**学习首页**，点击今天的任务开始阅读。点击“计划进度”可查看后续安排。

![学习首页中的今日任务、最近阅读和计划进度](docs/public/screenshots/home-task-cards.png)

### 4. 边读边问

选中公式，点击**问助手**，试着问“这里为什么要除以 P(B)？” 点击回答中的引用，核对教材里的定义。需要回顾的段落可以高亮或记笔记。

![学习空间与章节问答](docs/public/screenshots/reader.png)

### 5. 测验与复习

在阅读页发起**正式测验**。每卷至少 5 题，达到 **80 分**即完成任务。未通过时，按错题提示回读原文，确认已复习后重测。

想先练习可以选择**自主练习**，成绩不计入计划进度。组卷期间可继续阅读，在**生成任务**查看进度。

![自主练习](docs/public/screenshots/practice.png)

![生成任务](docs/public/screenshots/generation-tasks.png)

## 学习助手

在阅读页提问时，助手会参考当前章节。想对照多份教材，可以打开侧栏的**学习助手**，点击“＋ → 添加资料”，选择一个整库或跨库勾选文档。未指定范围时会检索全部个人资料。

![选择资料库](docs/public/screenshots/assistant-picker.png)

![库内文档](docs/public/screenshots/assistant-documents.png)

### 查看已选资料

输入框上方显示本次检索范围。移除标签会缩小或重置范围，原文件保留。切换范围后，仅参考同一对话中范围相同的历史消息。

![已选资料](docs/public/screenshots/assistant-files.png)

### 快捷提问

点击快捷消息，选一条提示词并编辑。按 Enter 发送，Shift + Enter 换行。

![学习助手](docs/public/screenshots/learning-assistant.png)

![快捷提示词](docs/public/screenshots/assistant-prompts.png)

### 继续历史对话

点击“对话记录”继续提问，或用“新对话”保留资料并重新开始。首轮问答节选可能用于生成对话主题，产生额外模型费用。

![对话页面](docs/public/screenshots/assistant-thread.png)

![对话记录](docs/public/screenshots/assistant-history.png)

## 常用操作

### 管理资料库和文档

按名称搜索资料库，打开卡片后可按文件夹、标签、格式、处理状态或收藏筛选。同名文件内容不同时，可另存或创建新版本，原课程仍引用原版本。

![资料库首页](docs/public/screenshots/library-list.png)

### 调整个人偏好和侧边栏

从左下角用户菜单打开“个人信息”，设置昵称、时区和每日学习时长。按 Enter 打开菜单，用方向键移动，按 Esc 关闭。

![用户菜单](docs/public/screenshots/user-menu.png)

![个人信息](docs/public/screenshots/profile-info.png)

在桌面端或宽于 650 像素的浏览器中，拖动一级导航右边的竖线可调整侧边栏宽度。默认宽度为 260 像素，展开时可调至 220–280 像素。向左拖过 180 像素会收起成 48 像素的图标栏。点击顶部按钮恢复之前的宽度，也可以将分隔线向右拖回展开范围。宽度和收起状态保存在本机。收起后，悬停或用 Tab 聚焦图标可查看名称。

![收起侧边栏](docs/public/screenshots/sidebar-compact.png)

![悬停或聚焦图标](docs/public/screenshots/sidebar-hint.png)

### 阅读、续读和知识图谱

- 顶栏可切换目录、助手和专注模式。点击 Aa 调整字号，窄窗口下从“更多”打开原文、书签或笔记。
- “最近阅读”保留最多 3 项已开始且资料可用的任务。有多个计划时，可按计划筛选今日和逾期任务。
- 在“知识图谱”选择课程和知识点，查看前置关系、关联章节和正式测验成绩。通过节点菜单继续学习或发起专项练习。未排期章节可阅读，不记录任务进度。

### 保存答案、补题和重试

- 多选题须完全答对。若显示“未同步”，请在当前窗口重试保存，看到“已同步”后再刷新、退出或交卷。历次成绩可在“测验记录”查看。
- “生成任务”显示最近 40 条建课或组卷记录。进行中可取消，失败或取消后可重试。删除记录会保留已生成的课程和试卷。已发出的模型请求可能计费。
- 关闭浏览器后服务仍会继续处理。退出桌面端会停止本机服务，重启后排队任务继续，已中断的生成请求需手动重试。
- 题目不足时最多生成 4 轮，每轮只补缺题，并向模型反馈已发现的问题。允许单选时，前两轮未补齐的多选题从第 3 轮开始改用同考点单选题。只选多选题的练习保持原题型。
- 正式测验必须足量。自主练习在 4 轮后若覆盖全部所选考点且达到目标题量的 80%（向上取整），可按实际题量开始。所有新题都须通过原文引用、选项、答案、去重检查和模型复核。
- 4 轮后仍无法组卷时，“生成任务”会显示已通过题数、首个缺题考点和本次遇到的问题。点击“处理失败”或“已取消”右侧的重试图标，或用 Tab 聚焦图标后按 Enter，可沿用仍符合要求的合格新题。生成成功或删除记录后清除暂存题目。旧版失败记录没有暂存题目。补题、复核和手动重试都可能产生模型费用。

## 在本机试用

LearnMind 提供 Web 服务和 Wails v2 桌面客户端，使用 SQLite，无需部署 Redis 或外部数据库。两端默认使用独立数据目录，学习记录不会自动同步。

解压对应系统的发布包。发布包内有 Web 服务和桌面程序。选择一种方式启动即可。初次试用请用测试邮箱和独立测试目录。正式帐号使用 SMTP 验证。

| 系统 | 桌面程序 | Web 服务 | 运行依赖 |
|---|---|---|---|
| macOS Apple 芯片或 Intel | LearnMind.app | learnmind-server | 系统 WebKit，程序采用本地临时签名，未公证 |
| Windows x64 | LearnMind.exe | learnmind-server.exe | Edge WebView2 Runtime，程序未做商业签名 |
| Linux ARM64 或 x64 | LearnMind | learnmind-server | Debian 12 兼容环境，桌面需 GTK 3 和 WebKitGTK 4.1 |

解压后，macOS 运行 `try-desktop.command` 或 `try-web.command`，Windows 使用同名的 `.cmd` 文件，Linux 在终端运行 `./try-desktop.sh` 或 `./try-web.sh`。macOS 包名中的 arm64 适用于 Apple 芯片，amd64 适用于 Intel。启动器所在目录应完整保留。Web 和桌面试用目录分别为主目录下的 `.learnmind-preview-web`、`.learnmind-preview-desktop`。Windows 使用 `%LOCALAPPDATA%\LearnMind-preview-web` 和 `%LOCALAPPDATA%\LearnMind-preview-desktop`。

**本机测试模式会将验证码直接返回给发起请求的人，无法验证邮箱归属。** 仅限本人独占的测试环境，请勿开启端口转发、接入局域网或用于正式帐号。试用启动器和正式启动使用不同数据目录。真实账户请在启动时移除 `LEARNMIND_LOCAL_MAIL`，通过环境变量配置 SMTP。

### 从终端启动 Web 试用版

**在本项目中直接启动 Web 试用版**

```sh
LEARNMIND_LOCAL_MAIL=1 LEARNMIND_DATA="$PWD/.build/tryout" ./dist/macos-arm64/learnmind-server
```

浏览器访问 [http://127.0.0.1:8098](http://127.0.0.1:8098)。如已使用提供的本地试用启动器，直接打开该地址。停止服务按 Ctrl+C。

**从发布包启动**　使用包内的试用脚本，或从终端进入解压目录。macOS 和 Linux 可运行下列命令。

```sh
LEARNMIND_LOCAL_MAIL=1 LEARNMIND_DATA="$HOME/.learnmind-preview-web" ./learnmind-server
```

Windows 可在 PowerShell 中运行以下命令。

```powershell
$env:LEARNMIND_LOCAL_MAIL = "1"
$env:LEARNMIND_DATA = "$HOME\.learnmind-preview-web"
.\learnmind-server.exe
```

## 选择模型服务商

服务商目录和图标随 LearnMind 发布。打开列表时只读取本应用的目录，搜索可使用中英文名称或模型 ID。当前内置 30 家服务商，生成、向量、重排序三个标签各显示 26、19、16 家，同一家可以出现在多个标签中。实际可用的模型和价格取决于你在服务商处开通的权限。

- 可从候选列表选择模型，也可输入独立部署名称。使用 OpenAI 兼容服务时选择“自定义”，手填根地址。自定义重排序使用 Cohere 兼容接口。Azure 需将地址模板中的 `{resource}` 换成真实资源名。
- 服务商如需两项凭据，按界面分别填写。如原服务商已不可用，请重新选择服务商、核对地址并验证启用。原凭据不会自动转移。模型配置按学习者隔离。切换服务商或地址会清空未提交的密钥，只有同一用途、服务商与地址才能留空沿用原凭据。

### 连接测试

点击“测试连接”检查当前草稿。结果保留在操作按钮上方，修改表单后清除。点击“验证并启用”会重新验证，通过后才保存。连接失败时，已启用的配置保持不变。用量记录中可查看本次失败的状态码和原因。

#### 排查连接错误

![模拟认证失败时的错误提示](docs/public/screenshots/model-check.png)

| 提示 | 建议操作 |
|---|---|
| 认证失败（HTTP 401） | 确认密钥来自当前服务商，仍然有效。直接填写密钥，无需附加 Authorization 请求头。 |
| 权限不足（HTTP 403） | 检查模型权限、来源 IP 白名单和服务商的访问限制。 |
| 模型或接口不存在（HTTP 404） | 核对模型 ID、部署名称和服务商的 API 根地址。 |
| 余额不足（HTTP 402）或额度不足（HTTP 429） | 查看服务商账户余额或用量上限。若提示请求过于频繁，稍后再试。 |
| 请求参数无效（HTTP 400 或 422） | 按具体提示检查密钥、协议或参数。 |

生成模型仅收到一条 `test` 消息。连接测试在支持时关闭思考，通常把输出限制为 1 个 Token。Responses 接口使用 16 个 Token。若服务商明确拒绝过小的输出上限，应用最多用 16 个 Token 复测一次。测试过程不发送个人学习资料。界面和记录只展示分类后的错误说明，避免泄露密钥或服务商返回的敏感内容。

### 资料索引

上传新文档或新版本后，后台自动解析正文、切分文本并建立全文索引。若已启用向量模型，还会把新文档的文本分块交给所选服务生成向量，服务商可能按用量收费。

配置向量模型时，验证只发送测试文本 `hello`。启用、换密钥或切换模型都不会重新处理已就绪的资料。之前仅有全文索引的资料仍可按原文搜索。切换模型后，原向量索引会保留，恢复原服务商、地址、模型和相关参数后可以继续使用。

![配置向量模型](docs/public/screenshots/embedding-settings.png)

### 设置模型单价

打开“个人设置 → 模型配置”，选定用途、服务商和模型 ID。生成模型分别按输入（缓存未命中）、输入（缓存命中）和输出计价。向量模型和重排序只使用输入单价。所有单价统一为人民币元 / 百万 Token。

点击**查询价格**，核对模型、地区及来源。只改价格时可直接“保存并采用”。新模型或其他配置有变动时，先“填入单价”，再“验证并启用”。

![价格预览](docs/public/screenshots/price-preview.png)

![AI 查价](docs/public/screenshots/price-ai.png)

#### 查价来源、指定官网页面与手动定价

1. 点击“查询价格”查看价格预览，核对型号、查询时间、来源和计费条件。普通查询不调用生成模型。DeepSeek 读取官方中文价目表，OpenRouter 读取官方生成或向量模型列表。阿里云百炼的向量与重排序模型会先核对官方详情页和价目表，能确认唯一的文本输入单价时直接显示。其他已映射的渠道按精确模型 ID 查询 [models.dev](https://models.dev/) 第三方目录。如未查到匹配报价，部分渠道可显示随 LearnMind 发布的内置参考价，请注意时效。
2. 部分渠道还支持 AI 查价。需先启用生成模型。应用会在同一服务商的官方价目表、模型详情页、目录关联的文档及匹配模型 ID 的站内链接中查找价格，每次最多读取 4 个页面。找到匹配的表格后，应用把渠道、用途、模型 ID 和相关表格片段交给已启用的生成模型选择行列。应用从原表读取单价，显示证据供核对。此操作可能产生费用，受个人预算限制，在用量记录中标为“AI 查价”。不会将学习资料和模型配置密钥发送给定价网站。
3. 如果自动查价遗漏了某个模型，可在支持 AI 查价的渠道点击“指定官网页面”，粘贴该服务商官方文档目录内的 HTTPS 链接，再点“从此页查价”。此操作使用生成模型，只核对指定页面。请移除网址中的查询参数，不支持跳转链接、第三方页面或需要登录的内容。查价结果可点击“查看来源”并对照“核对官网原文”。
4. 已保存且没有其他改动的模型可点击“保存并采用”，只更新价格，无需测试连接。新模型或有其他修改时，先点“填入单价”，再点“验证并启用”。未保存的查询结果一小时内有效，查询失败或取消不会替换当前价格。
5. 确认后，应用在本地按账号、渠道、地址、用途和模型 ID 保存最近采用的报价。切回同一模型可点击“查看已存价格”复用。后续请求直接读取本地价格，无需再次联网查价。服务商调价后请重新查询并保存。手动编辑单价输入框可改用固定价，手动改价后需“验证并启用”。

![单价输入框](docs/public/screenshots/split-pricing.png)

#### 费用计算、汇率与分时价格

例如，选择“重排序”、服务商“阿里云 DashScope”和模型 `qwen3-rerank`，保留默认服务地址，点击“查询价格”。[模型详情页](https://help.aliyun.com/zh/model-studio/qwen3-rerank)按地区列出文本输入价格。默认接口采用华北 2（北京）价格，忽略新加坡价格和批量折扣。按每百万输入 Token 0.5 元举例，2,000 个 Token 的预估费用为 0.001 元。阿里云重排序优先使用接口返回的 Token 数量，缺失时按字符估算。

美元价格使用查询时 [Frankfurter](https://frankfurter.dev/) 返回的美元兑人民币参考汇率，报价保存原价、汇率和汇率日期。汇率缺失或过期时不自动换算。DeepSeek 分时价按请求开始时的北京时间估算，周一至周五 09:00–12:00、14:00–18:00 为高峰，周末及中国法定节假日除外。农历节日和清明日期内置至 2030 年。含上下文阶梯的目录报价按单次输入 Token 数选档，缺少输入明细时使用基础档。

公开报价只用于估算文本 Token 费用。自定义地址、无匹配报价、网页无法解析、仅按次收费或存在专属折扣时，请核对服务商账单，能换算成 Token 单价的可手动设置。实际费用可能受地区、套餐及其他计费项影响。

- 常规输入量等于输入总量减去缓存命中量，包含缓存写入。将常规输入、缓存命中、输出的 Token 数分别乘以对应单价，加总后除以 1,000,000。例如输入 1,000 个 Token，其中命中 800 个，输出 500 个，三项单价依次为 4、0.5、8 元，预估费用为 (200 × 4 + 800 × 0.5 + 500 × 8) ÷ 1,000,000 = 0.0052 元。
- 缓存命中价留空时沿用普通输入价。其他单价留空表示未设置，明确填 0 表示该项免费。旧版已设置的正单价会沿用至各项，旧版的 0 仍表示未设置。修改单价不会重新计算历史费用。历史请求只有总金额时，汇总表会将这部分金额列为“未拆分”。
- 服务商未提供命中量时按普通输入价计算。只有总量或总量有未归类的部分时，若输入和输出单价均已设置，未归类部分按两者较高者估算，列为“未拆分”。完全未返回用量时按字符估算。

## 查看模型用量

点击左下角用户菜单，进入用量记录。默认统计近 30 天，可按近 7、30、90 天及模型筛选。日期按 UTC 划分。点击刷新可获取最新请求。

![用量记录](docs/public/screenshots/usage.png)

在“用量概览”上方的“个人 Token 预算”中输入正整数，点击“保存预算”或按 Enter。填 0 并保存可取消限制。预算按当前账号所有模型的历史用量累计，不按月重置，也不受下方筛选条件影响。累计用量达到或超过上限后，LearnMind 会暂停新的模型请求。将预算调高至超过累计用量或取消限制后即可重试。预算与个人信息分开保存。

### 对比趋势与导出 CSV

- 趋势图支持按天或按周查看，按周时从所选起始日每 7 天汇总，末周保留剩余天数。勾选“上一周期”可对比前一个等长时段。鼠标悬停或使用左右方向键可查看精确数值。导出 CSV 会包含当前粒度和已勾选的对比数据。
- 用量分布和请求明细可按模型或用途查看分布。概览和分布覆盖所选范围内全部请求，明细仅列出最新 100 次请求。已记录的重试和向量化分批请求分别计数。历史记录中未保存的细分数据用“—”表示，缓存读取与写入不重复加入总量。

![趋势图](docs/public/screenshots/usage-compare.png)

![用量分布和请求明细](docs/public/screenshots/usage-tables.png)

### 查看单次请求的分项费用

- 点击用量分布或最近请求表中的预估费用，展开分项费用明细。若部分单价未设置，金额仅包含已计价的部分，明细会列出未计价的 Token 数量。实际费用以服务商账单为准。

![分项费用明细](docs/public/screenshots/split-costs.png)

## 运行配置

| 环境变量 | 用途 |
|---|---|
| LEARNMIND_ADDR | Web 服务默认只监听 127.0.0.1:8098。桌面使用独立随机回环端口。 |
| LEARNMIND_DATA | Web 默认使用当前目录下的 data。桌面默认使用系统用户配置目录下的 LearnMind。两个进程请分别使用独立目录。 |
| SMTP_HOST、SMTP_PORT、SMTP_FROM | 邮件主机、端口和发件地址，默认端口 587。使用 STARTTLS 服务。 |
| SMTP_USER、SMTP_PASSWORD | SMTP 用户名和密码。不要写入代码或提交到仓库。 |
| PUBLIC_URL | 可选的 Web 公共地址。未设置时用一次性验证码重置密码。 |
| SYSTEM_AES_KEY | 可选的 32 字节密钥或其十六进制编码。未设置时首次启动在数据目录生成 master.key。不能随意更换或遗失。 |
| LEARNMIND_LLM_CHAT_TIMEOUT_SECONDS、LEARNMIND_LLM_STREAM_TIMEOUT_SECONDS | 非流式、流式模型请求的兜底超时，默认分别为 300 秒和 600 秒。已有调用期限时以调用方为准。 |
| LEARNMIND_LLM_STREAM_RAW_DUMP、LEARNMIND_LLM_STREAM_RAW_DUMP_DIR | 默认关闭。设为 1 时在 `~/.learnmind/investigate/llm-stream` 写入原始流数据。指定目录会直接启用记录。内容可能含敏感信息，仅在隔离测试环境中使用。 |
| SSRF_WHITELIST | 默认服务地址使用 HTTPS。仅限可信的私有部署，如需连接本机模型可显式允许 127.0.0.1。不要向不受信任的用户开放这类部署。 |

客户端在测试或验证启用时提交新凭据，保存时使用 AES-GCM 加密。其他学习数据使用 SQLite，本地目录需由操作系统保护。上传资料的正文、问题或试题证据会按使用的功能提交给已配置的模型。用量在供应商未返回实际计数时为估算，预算控制后续请求，无法限制单次请求的最终账单。

部署到本机之外时，请用 HTTPS 网关并关闭本地测试模式。当前版本不含跨设备同步。

## 备份与恢复

应用在启动时、运行期间每 15 分钟和正常退出时检查本机日期。有帐号数据时，每个自然日首次检查会在数据目录生成 `backups/YYYY-MM-DD/`，保留最近 7 个自然日，过期后下次检查时清理。应用停机期间不会执行备份。备份与数据库在同一台机器，请预留磁盘空间并使用操作系统的目录权限和磁盘加密。内置快照无法抵御整机丢失。

每份内置备份包含 SQLite 快照和 `deletions.jsonl`。删除资料、整库、标注、对话或注销时会把对象标识追加到尚未过期的删除记录。**请用恢复命令，并保留最新的删除记录。** 直接复制旧数据库可能使已删除的内容重新出现。外部备份需要单独同步删除记录并管理清理期限，模型服务商处的数据依其政策处理。

停用相关实例，选择仍在保留期内的日期目录。以下示例假设当前目录有 Web 二进制和 data 目录。Windows 请使用 `learnmind-server.exe`。

```sh
./learnmind-server -restore ./data/backups/2026-12-28 -into ./restored
LEARNMIND_DATA="$PWD/restored" ./learnmind-server
```

目标必须是尚不存在的目录。工具在隔离目录重放删除记录并执行 SQLite 完整性检查。恢复后旧密码、一次性验证码、登录令牌和模型配置均失效。请在受控环境中使用已配置的邮件重置密码，再配置学习者自己的模型。核验教材、搜索、阅读进度和成绩后再切换正式数据目录。正式恢复请勿使用显示验证码的本机试用启动器。

## 从源码构建

`python3 scripts/package.py` 生成的平台包和源码包均不包含项目根目录的 `README.md`、`AGENTS.md` 和 `docs/`。`go.mod` 仅随源码包分发。平台包和源码包均随附 `licenses/ThirdPartyNotices.txt`（上游版权和许可声明）与 `licenses/Components.txt`（依赖许可汇总）。打包会读取 `.build/vendor/` 和 `frontend/node_modules/` 重新生成依赖许可汇总，并校验每份 ZIP 内的两个文件。分发程序时请保留同级的 `licenses/` 目录。

本项目使用 Go 1.26+、CGO、C 编译器、SQLite 开发头文件、Node.js 22.12+ 和 npm。macOS 构建需要 Xcode 命令行工具和 Python 3.8+，Linux 需要 WebKitGTK 4.1 与 GTK 3 开发包，Windows 需要支持 CGO 的 MinGW 工具链。依赖版本由 go.mod、go.sum 和 frontend/package-lock.json 固定。

```sh
make install
make server
make test
make integration
make browser
```

- `make server` 先执行 Vue 类型检查、Vite 构建和 PDF.js 静态资源复制，随后生成 `bin/learnmind-server`。`make run` 和浏览器测试使用此 Web 程序。Go 内嵌资源位于 `web/bundle`。新签出代码请先执行 `make frontend`。
- `make desktop` 构建本机 Wails v2 客户端 `bin/LearnMind`，无需安装 Wails CLI。在 macOS 上还会执行 `make mac` 对应的打包步骤，按本机架构更新应用包及 Web 程序，并验证临时签名。Apple 芯片的输出目录为 `dist/macos-arm64/`。构建时会检查两个程序的 Go 入口，防止将 Web 服务装进桌面应用。
- 启动 `try-desktop.command` 后应出现独立的 LearnMind 窗口，内嵌服务使用随机回环端口。`try-web.command` 默认在终端输出 `http://127.0.0.1:8098`，可用浏览器访问。
- `make cross` 需要 Docker BuildKit。在 Linux 构建平台上生成对应架构的 Linux 程序及 Windows x64 程序，输出到 .build/cross。构建使用临时 vendor 目录。可用 `make linux-x64` 单独构建 Linux x64，用 `GOARCH=amd64 sh scripts/build-mac.sh` 在 Apple 芯片机器交叉构建 Intel Mac 包。不同架构需要在对应环境重新验证。
- `make integration` 和 `make browser` 使用 Python 3 测试协议服务，后者另需本地 Chrome。测试占用 18096 和 18097 回环端口，不与线上模型交互。
- 本地开发时启动 Web 服务后，在 frontend 中运行 `npm run dev`，Vite 将 API 转发到 8098。

- macOS 可运行 `python3 scripts/release_check.py dist/macos-arm64/learnmind-server`。脚本在临时目录和回环地址上启动发布版及测试邮箱，核对注册、日备份、隔离恢复、重置密码及资料库读回。

### 构建与测试目录

| 路径 | 用途与清理方式 |
|---|---|
| `bin/`、`web/bundle/` | 本机程序和内嵌前端资源，由构建命令生成。 |
| `.build/logs/` | 浏览器和集成测试的服务日志，同名日志在下次运行时覆盖。 |
| `.build/results/` | Playwright 按用例存放截图和诊断文件，下次运行前自动清理。需长期保留的截图请先检查隐私信息，再复制到 `docs/public/screenshots/`。 |
| `.build/browser-*` | 浏览器测试的独立数据目录，脚本退出时停止服务并删除本次创建的目录。 |
| `.build/cache/` | 默认 Go 构建缓存。停止构建后可在项目根目录执行 `GOCACHE="$PWD/.build/cache" go clean -cache`，下次编译会重建。 |
| `.build/vendor/`、`.build/cross/`、`.build/linux-amd64/` | 跨平台构建和发布打包使用的依赖及产物。 |
| `dist/` | 各平台程序、发布压缩包和校验文件。本机构建不会刷新 ZIP 包。 |

请勿整体删除 `.build/`。按本文试用命令启动的 Web 服务会在 `.build/tryout/` 保存账号、资料和密钥。

各模块的验收步骤和预期结果见[端到端验收清单](docs/public/需求文档/v1.0/LearnMindV1.0.md#acceptance)。

[产品需求](docs/public/需求文档/v1.0/LearnMindV1.0.md) · [UI 设计规范](docs/public/UI规范/LearnMind%20UI%20风格与设计规范.md)
