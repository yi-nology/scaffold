# Scaffold 项目脚手架

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go" alt="Go Version">
  <img src="https://img.shields.io/badge/Vue-3.x-4FC08D?style=flat-square&logo=vue.js" alt="Vue Version">
  <img src="https://img.shields.io/badge/Docker-20.10+-2496ED?style=flat-square&logo=docker" alt="Docker">
  <img src="https://img.shields.io/github/license/yi-nology/scaffold?style=flat-square" alt="License">
  <img src="https://img.shields.io/badge/platform-linux%20%7C%20macos%20%7C%20windows-blue?style=flat-square" alt="Platform">
</p>

现代化的全栈项目脚手架工具：**CLI + Web** 双入口，一键生成含模板变量渲染的完整项目（Vue 示例模板 / CloudWeGo+oekit 微服务模板等）。

> **v1.1**：本地模板自动发现、非交互 CLI（`--yes` / `--set`）、生成器校验与二进制保护、配置密钥不再入库。  
> **v1.2**：路径穿越防护、`POST /api/templates/reload`、CLI `--dry-run`、SPA 静态（`web/dist`/`STATIC_DIR`）、GitHub Actions CI、前端必填校验。
> **v1.3 oekit**：Go 1.26 + oekit 矩阵（bootstrap/hertz/middleware/logx/core/gormx/redisx/metrics/tracing）；去掉 zap/viper；标准中间件栈与优雅关停。  
> **v1.4**：BizError 统一错误载体、`/buildVersion` 版本注入（LDFLAGS）、Docker 静态构建、`make smoke-server`、生成接口可选鉴权。  
> **v1.5**：生成后 hooks（`hooks.post` / 自动 `go mod tidy`）、默认 `extra_paths` 挂载 cloudwego-template、CI 增加 web 构建。

## 🌟 项目特色

- **🎯 全栈一体化**：CLI + Web，模板变量渲染、本地/远程模板统一管理
- **📦 本地模板自动发现**：`templates/**/scaffold.yaml` 与 `extra_paths` 开箱即用
- **⚡ 非交互生成**：`scaffold init -t <id> --set k=v --yes`，适配 CI
- **🔐 安全认证**：可选 API Access Key（常数时间比较）；密钥走环境变量
- **💾 数据持久化**：SQLite 外部挂载，数据安全可靠
- **🎨 现代化界面**：响应式设计，暗黑主题，流畅交互体验

## 🚀 快速开始

### 1. 克隆项目

```bash
git clone https://github.com/yi-nology/scaffold.git
cd scaffold
```

### 2. 启动服务

**开发环境：**
```bash
# 启动前端开发服务器
make dev-web

# 启动后端服务
make dev
```

**生产环境：**
```bash
# 进入部署目录
cd deploy

# 使用中国网络优化（推荐）
./deploy-cn.sh optimize
./deploy-cn.sh up

# 或标准部署
./deploy.sh up
```

### 3. 访问应用

- **Web 界面**：http://localhost:3000
- **API 文档**：http://localhost:9090/swagger
- **健康检查**：http://localhost:9090/health

## 🏗️ 技术架构

```mermaid
graph TD
    A[用户浏览器] --> B[Nginx反向代理]
    B --> C[Vue 3 前端]
    B --> D[Go Hertz后端]
    D --> E[SQLite数据库]
    
    subgraph "容器化部署"
        B
        C
        D
        E
    end
    
    subgraph "数据持久化"
        F[data目录] --> E
        G[templates目录] --> D
    end
```

## 📁 项目结构

```
scaffold/
├── cmd/scaffold/          # CLI 命令行工具
│   ├── main.go           # 程序入口
│   └── cli.go            # 命令行接口
├── internal/              # 核心业务逻辑
│   ├── server/           # HTTP 服务
│   ├── config/           # 配置管理
│   ├── generator/        # 项目生成器
│   └── template/         # 模板引擎
├── pkg/                   # 公共组件库
│   ├── database/         # 数据库封装
│   └── zip/              # ZIP 打包工具
├── web/                   # Vue 3 前端应用
│   ├── src/              # 源代码
│   │   ├── components/   # Vue 组件（模板列表、模板详情、配置表单等）
│   │   ├── stores/       # Pinia 状态管理
│   │   └── locales/      # 国际化（中文/英文）
│   ├── public/           # 静态资源
│   └── package.json      # 前端依赖
├── deploy/                # Docker 部署配置
│   ├── backend/          # 后端 Docker 配置
│   ├── frontend/         # 前端 Docker 配置
│   ├── docker-compose.yml # 服务编排
│   └── deploy-cn.sh      # 中国网络优化脚本
├── templates/             # 项目模板
│   └── example/web/      # Web 项目示例模板
├── Makefile              # 构建脚本
└── go.mod                # Go 模块依赖
```

## 🛠️ 核心功能

### CLI 命令行工具

```bash
# 构建 CLI 工具
make build-go

# 列出模板（自动扫描 ./templates/**/scaffold.yaml + template.extra_paths）
./bin/scaffold list

# 交互式生成
./bin/scaffold init my-project

# 非交互 / CI 生成（推荐）
./bin/scaffold init my-project -t web -o ./out --yes
./bin/scaffold init my-app -t web --set css_framework=none --set dark_mode=false --yes
./bin/scaffold init my-app -t web --dry-run --yes   # 只校验并列出文件

# 指定配置（可挂载 cloudwego-template 等外部路径）
./bin/scaffold --config ./configs/config.yaml list

# 查看帮助
./bin/scaffold --help
./bin/scaffold init --help
```

**非交互参数：**

| 参数 | 说明 |
|------|------|
| `-t, --template` | 模板 ID（`scaffold list` 查看） |
| `-o, --output` | 输出根目录（默认 `.`） |
| `--set k=v` | 覆盖变量，可重复 |
| `-y, --yes` | 非交互（必填变量需已给默认值或 `--set`） |

生成物目录结构由模板 `files.target` 决定（通常为 `{{.project_name}}/`），CLI **不会**再套一层同名目录。

**本地模板自动发现：**

1. `template.storage_path`（默认 `./templates`）下递归查找含 `scaffold.yaml` 的目录  
2. `template.extra_paths` 中的额外路径（如 `../cloudwego-template`）  
3. 数据库中已登记的远程模板  

示例 `configs/config.yaml`：

```yaml
template:
  storage_path: "./templates"
  extra_paths:
    - "../cloudwego-template"
```

### Web 图形界面

访问 http://localhost:3000 使用图形化界面：
- 🎨 模板选择和配置
- 📋 模板详情展示（版本、许可证、技术标签、关键词、相关链接、变量概览）
- ⚙️ 项目参数设置（支持文本、数字、枚举、布尔等字段类型）
- 📦 一键生成和下载
- 🔄 异步模板管理

### scaffold.yaml 模板配置

每个模板仓库根目录需包含 `scaffold.yaml` 文件，定义模板元信息和可配置变量：

```yaml
name: "My Template"
version: "1.0.0"
description: "模板描述"
author: "作者"
repository: "https://github.com/user/repo"
homepage: "https://github.com/user/repo#readme"
bugs: "https://github.com/user/repo/issues"
license: "MIT"
keywords: [go, hertz, microservice]
tags: [go, hertz, cloudwego]

variables:
  - name: project_name
    type: string
    default: "my-service"
    prompt: "项目名称"
    required: true
    group: "Basic"
  - name: db_driver
    type: enum
    options: [sqlite, mysql, postgres]
    default: "sqlite"
    prompt: "数据库类型"
    group: "Database"
  - name: enable_redis
    type: boolean
    default: false
    prompt: "启用 Redis"
    group: "Features"

files:
  - source: "."
    target: "{{.project_name}}/"
    template: true

ignore:
  - ".git"
  - "scaffold.yaml"
```

支持的变量类型：`string`、`number`、`boolean`、`enum`

### API 接口

```bash
# 获取模板列表
curl http://localhost:9090/api/templates

# 生成项目
curl -X POST http://localhost:9090/api/generate \
  -H "Content-Type: application/json" \
  -d '{"template_id":"web","config":{"project_name":"my-app"}}'

# 下载生成的项目
curl http://localhost:9090/api/download/{task_id} -o project.zip
```

## 🔧 开发环境搭建

### 前置要求

- Go 1.21+
- Node.js 18+
- Docker 20.10+（可选，用于部署测试）

### 本地开发

```bash
# 安装依赖
make install

# 启动前端开发服务器
make dev-web
# 访问 http://localhost:3000

# 启动后端服务
make dev
# API 服务运行在 http://localhost:9090

# 构建项目
make build
```

### 代码质量

```bash
# 运行测试
make test

# 代码格式化
make fmt

# 静态检查
make vet
```

## 🐳 Docker 部署

### 标准部署

```bash
cd deploy
./deploy.sh up
```

### 中国网络优化部署

```bash
cd deploy
./deploy-cn.sh optimize  # 首次运行配置镜像源
./deploy-cn.sh up        # 启动服务
```

### 环境变量配置

创建 `deploy/.env` 文件：

```bash
# ===== 服务端口 =====
FRONTEND_PORT=80
BACKEND_PORT=9090

# ===== 服务器配置 =====
PORT=9090
HOST=0.0.0.0
CACHE_DIR=./cache
DEBUG=false

# ===== 安全配置 =====
ACCESS_KEY=your-secret-key  # API 访问密钥（可选）

# ===== 数据库配置 =====
DB_ENABLE=true
DB_DRIVER=sqlite
DB_NAME=./data/scaffold.db

# ===== 日志配置 =====
LOG_LEVEL=info
LOG_FORMAT=text

# ===== 应用设置 =====
TZ=Asia/Shanghai
```

## 🔐 安全特性

### API 认证

支持可选的访问密钥认证：

```bash
# 启用认证
export ACCESS_KEY=your-secure-key

# API 请求（带认证）
curl -H "Authorization: Bearer your-secure-key" \
     http://localhost:9090/api/templates
```

### 容器安全

- 使用非 root 用户运行容器
- 启用健康检查机制
- 网络隔离和端口限制
- 定期安全更新

## 📊 监控与维护

### 服务状态

```bash
# 查看服务状态
docker-compose ps

# 查看实时日志
docker-compose logs -f

# 查看资源使用
docker stats
```

### 数据管理

```bash
# 备份数据库
cp deploy/data/scaffold.db deploy/data/scaffold_backup.db

# 查看数据库内容
sqlite3 deploy/data/scaffold.db

# 管理模板文件
ls deploy/templates/
```

## 🌍 中国网络优化

针对中国开发者特别优化：

### 镜像源加速
- **Docker Hub**：阿里云、网易、中科大镜像源
- **Go Modules**：goproxy.cn 国内代理
- **NPM**：npmmirror.com 淘宝镜像
- **Alpine Packages**：阿里云镜像源

### 构建优化
```bash
# 使用优化脚本
./deploy-cn.sh optimize  # 配置镜像源
./deploy-cn.sh rebuild   # 快速构建
```

## 🤝 贡献指南

欢迎参与项目开发！

### 开发流程

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

### 代码规范

- Go 代码遵循 [Effective Go](https://golang.org/doc/effective_go.html)
- Vue 代码使用 ESLint + Prettier
- 提交信息使用 conventional commits 格式

## 📈 性能基准

| 场景 | 标准构建 | 优化构建 | 提升幅度 |
|------|----------|----------|----------|
| 首次构建 | ~300s | ~150s | 50% |
| 增量构建 | ~60s | ~30s | 50% |
| 镜像大小 | 180MB | 120MB | 33% |

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 🙏 致谢

感谢以下开源项目的贡献：

- [Vue.js](https://vuejs.org/) - 前端框架
- [Go](https://golang.org/) - 后端语言
- [Hertz](https://github.com/cloudwego/hertz) - HTTP 框架
- [Docker](https://www.docker.com/) - 容器化平台
- [SQLite](https://www.sqlite.org/) - 嵌入式数据库

## 📞 联系方式

- **项目主页**：[https://github.com/yi-nology/scaffold](https://github.com/yi-nology/scaffold)
- **问题反馈**：[Issues](https://github.com/yi-nology/scaffold/issues)
- **功能讨论**：[Discussions](https://github.com/yi-nology/scaffold/discussions)
- **贡献代码**：[Pull Requests](https://github.com/yi-nology/scaffold/pulls)

---
<p align="center">
  Made with ❤️ by <a href="https://github.com/yi-nology">yi-nology</a>
</p>
