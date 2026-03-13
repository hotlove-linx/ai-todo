# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Todo 桌面应用，前后端分离架构。功能包括：任务管理（优先级、截止时间、重复、分类）、任务提醒、任务统计、用户认证（登录/登出/免登录）。

## Tech Stack

- **前端 (client/)**: Vue 3 + TypeScript + Vite + Electron，状态管理用 Pinia，路由用 vue-router (hash mode)，图表用 ECharts，HTTP 用 Axios
- **后端 (server/)**: Go + Gin + GORM + MySQL，JWT 认证

## Common Commands

### 前端 (在 `client/` 目录下)

```bash
npm run dev              # 启动 Vite 开发服务器 (port 5173)
npm run electron:dev     # 启动 Electron + Vite 联合开发
npm run build            # 构建前端
npm run electron:build   # 构建 Electron 桌面应用
npm run typecheck        # TypeScript 类型检查
```

### 后端 (在 `server/` 目录下)

```bash
go run .                 # 启动后端服务 (port 8080)
go test -v               # 运行 API 集成测试
go test -run TestXxx -v  # 运行单个测试
```

## Architecture

### 后端分层结构

`main.go` → `routes/` → `handlers/` → `services/` → `models/`

- **config/**: 硬编码配置（数据库连接、JWT 密钥、服务端口），无环境变量
- **models/**: GORM 模型定义 (User, Task, Category, Reminder, RepeatRule) + 统一响应结构 Response
- **services/**: 业务逻辑层，每个 service 接收 `*gorm.DB`
- **handlers/**: HTTP 处理层，解析请求参数并调用 service
- **middleware/**: CORS、JWT 认证、请求日志
- **utils/**: JWT token 生成/解析、密码 bcrypt 加密
- **routes/routes.go**: 集中路由注册，公开路由 `/api/auth/*`，认证路由需 Bearer token

数据库使用 GORM AutoMigrate 自动建表，应用启动时会自动创建数据库 `todo_app`。

### 前端结构

- **api/request.ts**: Axios 实例，baseURL `http://localhost:8080/api`，自动附加 JWT token，401 时清除登录态并跳转
- **api/**: 按资源拆分的 API 模块 (auth, task, category, reminder, repeat, stats)
- **stores/**: Pinia stores (auth, task, category, notification)
- **views/**: 页面组件 (Login, Register, Home, Stats, Settings)
- **components/**: 可复用组件 (TaskItem, TaskList, TaskForm, TaskDetail, Sidebar, Modal, Toast)
- **router/**: 使用 hash history，通过 `meta.requiresAuth` + navigation guard 控制认证
- **electron/main.cjs**: Electron 主进程入口

### API 约定

- 所有 API 返回统一格式：`{ code: number, message: string, data: any }`
- `code: 0` 表示成功，非 0 表示错误
- 认证接口返回 401 时前端自动清除 token 并跳转登录页

## Documentation

`docs/` 目录包含：API.md (接口文档)、PRD.md (需求文档)、TestCases.md (测试用例)、TestReport.md (测试报告)、UI-Design.md (UI 设计)。
