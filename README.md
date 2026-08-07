# md2wechat

把Markdown变成公众号排版。Convert Markdown to WeChat-editor-ready HTML.

`md2wechat`把Markdown转换成内联样式HTML，复制粘贴进微信公众号编辑器即可直接使用。它同样适用于任何只接受内联样式的富文本平台（邮件、博客后台等）。所有样式内联，无需登录、无需联网、内容不出本机。

Built by [ConfigCrate](https://configcrate.com/).

## 为什么用CLI / Why a CLI

- **隐私**：内容只在本地转换，不会上传到任何在线编辑器
- **可集成**：写作流里一条命令完成，支持CI和批量处理
- **轻量**：单文件二进制，无依赖，双击即用
- **开源免费**：对比秀米、135编辑器等在线工具的会员体系

## 安装 / Install

```bash
go install github.com/configcrate/md2wechat@latest
```

或者从[GitHub Releases](https://github.com/configcrate/md2wechat/releases)下载对应平台的二进制。

## 用法 / Usage

### 方式一：拖拽（推荐，零门槛）

把 `.md` 文件直接**拖到** `md2wechat` 图标上松开，程序自动在同目录生成同名 `.html` 预览文件，并弹出提示框。双击打开预览文件，点绿色按钮「复制排版代码」，到公众号编辑器里 Ctrl+V 粘贴即可。全程不用命令行。

### 方式二：命令行

```bash
# 输出HTML片段到终端（复制粘贴到公众号编辑器）
md2wechat article.md

# 输出到文件
md2wechat article.md -o article.html

# 生成完整HTML，浏览器里预览排版效果
md2wechat article.md --standalone -o preview.html

# 自定义配色
md2wechat article.md --font-size 17 --color "#333333" --link-color "#1a73e8"
```

### 参数 / Flags

| Flag | 默认值 / Default | 说明 / Description |
|------|------|------|
| `-o` | stdout | 输出文件 / Output file（拖拽模式自动生成，无需指定） |
| `--standalone` | false | 输出完整HTML文档（浏览器预览）/ Full HTML document |
| `--font-size` | 16 | 正文字号px / Base font size |
| `--color` | `#3f3f3f` | 正文颜色 / Body text color |
| `--link-color` | `#576b95` | 链接颜色（微信默认蓝）/ Link color |
| `--version` | | 版本号 / Version |

参数可以放在文件前后任意位置。Flags work before or after the file name.

## 支持的元素 / Supported syntax

| 元素 | 说明 |
|------|------|
| 标题 `#`~`######` | 逐级缩小的字号 |
| 加粗、斜体、行内代码 | 微信风格配色 |
| 代码块 ` ``` ` | 灰底等宽，横向滚动 |
| 有序/无序列表 | 支持嵌套 |
| 引用 `>` | 左侧竖线+浅灰底 |
| 表格 | 带边框和对齐（微信编辑器支持） |
| 图片 | 自动圆角+100%宽度（图片需先传到公众号素材库） |
| 链接、分割线、自动链接 | 微信蓝色链接 |

## 效果示例 / Example

输入markdown：

```markdown
# 标题

这是一段**加粗**文字和`行内代码`。

> 引用内容

| 名称 | 状态 |
|:-----|:----:|
| llms-txt-generator | ✅ |
```

输出内联样式HTML，粘贴到公众号编辑器即得对应排版。

## 开发 / Development

```bash
go test ./...   # 单元+集成测试
go vet ./...
go build -ldflags "-X main.version=0.1.0" ./cmd/md2wechat
```

测试覆盖全部渲染元素、HTML转义安全、中英文内容、CLI参数顺序等。

## 生态 / Ecosystem

- [llms-txt-generator](https://github.com/configcrate/llms-txt-generator)：为任意网站生成llms.txt
- [llms-link-check](https://github.com/configcrate/llms-link-check)：llms.txt链接健康检查
- [gtwm](https://github.com/configcrate/git-worktree-manager)：git worktree管理工具

更多DX工具与评测见[ConfigCrate](https://configcrate.com/)。

## License

MIT
