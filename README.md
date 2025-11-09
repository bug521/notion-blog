# Notion Blog Webhook Handler

一个高效、灵活的Notion到静态博客转换器，通过Webhook自动化将Notion数据库内容转换为Markdown文件，并可选地推送到GitHub仓库。

![Version](https://img.shields.io/badge/version-1.0.0-blue.svg)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8.svg)
![License](https://img.shields.io/badge/license-MIT-green.svg)

## ✨ 特性

- 🚀 **自动化转换**: Webhook触发后自动转换Notion页面为Markdown
- 📦 **智能批处理**: 聚合多次更新，减少不必要的构建
- ⏱️ **推送节流**: 可配置的推送策略，避免频繁触发CI/CD
- 🖼️ **图片处理**: 自动下载并优化Notion中的图片
- 🎯 **灵活映射**: 支持自定义字段映射，适配不同静态站点生成器
- 🔄 **GitHub集成**: 可选自动推送到GitHub仓库
- 📝 **详细日志**: 完整的操作日志，便于调试和监控
- 🔧 **YAML配置**: 简洁的配置文件，支持环境变量覆盖

## 🏗️ 支持的静态站点生成器

- ✅ **Astro**
- ✅ **Hugo**
- ✅ **Gatsby**
- ✅ **Next.js** (静态导出)
- ✅ **Jekyll**
- ✅ **任何支持Markdown的静态站点**

## 📋 前置要求

### 1. Notion数据库配置

创建Notion数据库，包含以下**必需字段**：

| 字段名 | 类型 | 必填 | 说明 | 示例 |
|--------|------|------|------|------|
| **Title** | Title | ✅ | 文章标题 | "如何使用React构建应用" |
| **Slug** | Text | ✅ | URL友好标识符 | "react-build-guide" |
| **PublishDate** | Date | ✅ | 发布日期 | 2025-11-09 |
| **IsPublish** | Checkbox | ✅ | 是否发布 | true/false |

可选字段：

| 字段名 | 类型 | 说明 | 示例 |
|--------|------|------|------|
| **Tags** | Multi-select | 标签列表 | ["技术", "教程"] |
| **Description** | Text | 文章摘要 | "学习React基础知识" |
| **Author** | Text/People | 作者 | "张三" |
| **Category** | Select | 分类 | "前端开发" |
| **Cover** | File | 封面图片 | [自动提取] |
| **UpdatedAt** | Last edited time | 最后编辑时间 | [Notion自动] |

> 💡 **Tip**: 字段名必须完全匹配上述表头（大小写敏感）

### 2. Notion集成设置

1. 在Notion中创建数据库（如上表结构）
2. 复制数据库ID（从URL中获取）
3. 创建Notion集成：
   - 访问 [https://developers.notion.com/](https://developers.notion.com/)
   - 点击 "New integration"
   - 获取Internal Integration Token

4. 分享数据库给集成：
   - 打开数据库页面
   - 点击 "Share" → "Invite"
   - 搜索你的集成名称并添加

### 3. Notion自动化设置

1. 在数据库中添加 "Automations" 列
2. 创建新的Automation:
   - **Trigger**: When property is changed → IsPublish = true
   - **Action**: Send webhook
   - **Webhook URL**: `https://your-domain.com/webhook/notion/auto` 或 `http://localhost:8231/webhook/notion/auto` (开发环境)

## 🚀 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/your-username/notion-blog.git
cd notion-blog
```

### 2. 配置

复制配置模板：
```bash
cp config.yaml.example config.yaml
```

编辑 `config.yaml`:

```yaml
# Notion API配置
notion_api_key: "secret_xxx"

# 输出目录（本地静态站点根目录）
output_dir: "/path/to/your/blog/posts"
output_image_dir: "/path/to/your/blog/images"

# GitHub推送配置（可选）
github:
  enabled: true
  branch: "main"
  base_dir: "/path/to/your/blog/repo"  # 博客仓库本地路径
  commit_message: "Update: Automated publish from Notion webhook - {date}"
```

### 3. 启动服务

```bash
go run ./cmd/server
```

或构建后运行：
```bash
go build ./cmd/server
./notion-blog
```

服务默认运行在 `http://localhost:8231`

### 4. 测试

发送测试webhook：
```bash
curl -X POST http://localhost:8231/webhook/notion/auto \
  -H "Content-Type: application/json" \
  -d @logs/notion-automation.json
```

检查日志：
```bash
tail -f logs/info.log
```

## 📁 项目结构

```
notion-blog/
├── cmd/server/              # 主程序入口
│   └── main.go
├── internal/                # 内部包
│   ├── config/              # 配置管理
│   │   └── config.go
│   ├── converter/           # Markdown转换器
│   │   ├── mapper.go        # 字段映射
│   │   └── markdown.go      # Markdown生成
│   ├── github/              # GitHub集成
│   │   ├── client.go        # Git操作
│   │   └── strategy.go      # 推送策略
│   ├── handler/             # Webhook处理
│   │   └── webhook.go
│   ├── logger/              # 日志系统
│   │   └── logger.go
│   ├── models/              # 数据模型
│   │   └── models.go
│   ├── notion/              # Notion API客户端
│   │   └── client.go
│   └── utils/               # 工具函数
│       └── image.go         # 图片处理
├── logs/                    # 日志文件
│   ├── info.log
│   ├── warn.log
│   └── error.log
├── config.yaml.example      # 配置模板
├── config.yaml              # 配置文件（git忽略）
├── go.mod
├── go.sum
└── README.md
```

## ⚙️ 详细配置

### 字段映射 (Field Mapping)

自定义Notion字段到Markdown frontmatter的映射：

```yaml
field_mapping:
  title: "title"         # 标题 → title
  slug: "slug"           # 标识符 → slug
  publish_date: "pubDate" # 发布日期 → pubDate
  tags: "tags"           # 标签 → tags
  description: "description" # 摘要 → description
  cover: "cover"         # 封面 → cover
  is_publish: "draft"    # 发布状态 → draft
  update_at: "updated"   # 更新时间 → updated
  author: "author"       # 作者 → author
  category: "category"   # 分类 → category
  date_format: "2006-01-02" # 日期格式
```

**说明**:
- 键: Notion数据库中的字段名
- 值: Markdown frontmatter中的字段名
- 留空: 不输出该字段

### 推送策略 (Push Strategy)

控制何时推送变更到GitHub：

```yaml
push_strategy:
  enabled: true              # 启用推送策略

  time_window: 60            # 时间窗口（分钟）
  max_pushes: 1              # 最大推送次数

  batch_changes: true        # 启用批处理
  batch_timeout: 5           # 批处理超时（分钟）

  skip_if_no_changes: true   # 无变化时跳过推送
```

**工作原理**:
1. **节流**: 限制指定时间窗口内的最大推送次数
2. **批处理**: 等待一段时间聚合多次变更，减少推送频率
3. **智能推送**: 当有变更时，根据策略决定是否立即推送

### 日志配置

```yaml
logging:
  enabled: true              # 启用文件日志
  directory: "./logs"        # 日志目录
  max_size_mb: 10            # 单个日志文件最大10MB
  max_files: 5               # 保留5个历史文件
  console: true              # 同时输出到控制台
  level: "info"              # 日志级别: info/warn/error
```

## 🔧 环境变量

所有配置都可以通过环境变量覆盖：

```bash
export NOTION_API_KEY="secret_xxx"
export OUTPUT_DIR="/path/to/posts"
export GITHUB_BRANCH="main"
export GITHUB_BASE_DIR="/path/to/repo"
export LOG_LEVEL="debug"
# ...
```

环境变量优先级高于配置文件。

## 🐛 常见问题

### Q: 如何调试webhook问题？

A: 查看日志文件：
```bash
# 查看错误日志
tail -f logs/error.log

# 查看所有日志
tail -f logs/info.log
```

### Q: 生成的Markdown为空？

A: 检查配置：
1. 确认 `config.yaml` 中字段映射正确
2. 确认Notion数据库字段名匹配
3. 确认Notion API Key有权限访问数据库

### Q: 图片无法下载？

A: 检查：
1. 确认 `output_image_dir` 目录存在且可写
2. 确认图片URL可公开访问（Notion图片通常需要签名）
3. 检查网络连接

### Q: GitHub推送失败？

A: 常见原因：
1. **SSH未配置**: 确保SSH密钥已添加 `ssh -T git@github.com`
2. **用户信息缺失**: 配置git用户 `git config user.name/email`
3. **仓库未克隆**: 确保 `base_dir` 是已克隆的git仓库
4. **权限不足**: 检查GitHub对仓库的访问权限

### Q: 如何手动触发推送？

A: 当前版本没有HTTP端点，但可以：
1. 修改一篇文章触发automation
2. 或临时调整 `batch_timeout` 为较小值

### Q: 支持多个数据库吗？

A: 当前版本支持单个数据库。要支持多个，需要：
1. 创建多个webhook端点
2. 或修改handler支持数据库ID路由

## 📝 日志格式

### 标准日志
```
INFO 2025/11/09 12:41:18 logger.go:128: GitHub push skipped: Push queued for batch
```

### Webhook日志
存储在 `logs/webhook/` 目录，按页面ID分组：
```
webhook/2a5ee7be-0d6f-804e-9f20-c31b2bcce73c/2025-11-09.json
```

## 🤝 贡献

欢迎提交Issue和Pull Request！

1. Fork项目
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 📄 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件

## 🙏 致谢

- [Notion API](https://developers.notion.com/)
- [Gin Web Framework](https://gin-gonic.com/)
- [Go](https://golang.org/)

---

**支持**: 如有问题请提交 [GitHub Issue](https://github.com/your-username/notion-blog/issues)
