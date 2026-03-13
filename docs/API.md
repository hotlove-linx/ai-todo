# Todo 应用后端 API 文档

## 基础信息

- **Base URL**: `http://localhost:8080/api`
- **Content-Type**: `application/json`
- **认证方式**: JWT Bearer Token（在 Header 中携带 `Authorization: Bearer <token>`）

## 统一响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

### 错误码说明

| 错误码 | 说明 |
|--------|------|
| 0 | 成功 |
| 400 | 请求参数错误 |
| 401 | 未认证 / Token 无效或过期 |
| 403 | 无权限 |
| 404 | 资源不存在 |
| 409 | 资源冲突 |
| 429 | 请求过于频繁（账号锁定） |
| 500 | 服务器内部错误 |

---

## 1. 用户认证模块

### 1.1 用户注册

**POST** `/api/auth/register`

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名，4-20字符，支持字母、数字、下划线 |
| password | string | 是 | 密码，8-32字符，需包含字母和数字 |
| confirm_password | string | 是 | 确认密码，需与password一致 |

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "username": "testuser"
  }
}
```

### 1.2 用户登录

**POST** `/api/auth/login`

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| username | string | 是 | 用户名 |
| password | string | 是 | 密码 |
| remember_days | int | 否 | 免登录天数：0（默认）、7、14、30 |

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_at": 1700000000,
    "user": {
      "id": 1,
      "username": "testuser"
    }
  }
}
```

**错误响应**:
- 用户名不存在：`{"code": 401, "message": "用户名不存在"}`
- 密码错误：`{"code": 401, "message": "密码错误"}`
- 账号锁定：`{"code": 429, "message": "账号已被锁定，请15分钟后再试"}`

### 1.3 用户退出

**POST** `/api/auth/logout`

> 需要认证

**响应示例**:

```json
{
  "code": 0,
  "message": "success"
}
```

### 1.4 修改密码

**PUT** `/api/user/password`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| old_password | string | 是 | 原密码 |
| new_password | string | 是 | 新密码，8-32字符，需包含字母和数字 |
| confirm_password | string | 是 | 确认新密码 |

**响应示例**:

```json
{
  "code": 0,
  "message": "success"
}
```

---

## 2. 任务模块

### 2.1 创建任务

**POST** `/api/tasks`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 任务标题，1-100字符 |
| description | string | 否 | 任务描述，最多500字符 |
| category_id | uint | 否 | 所属分类ID |
| priority | int | 否 | 优先级：0-紧急 1-高 2-普通(默认) 3-低 |
| due_time | string | 否 | 截止时间，ISO 8601格式 |

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "user_id": 1,
    "title": "完成项目报告",
    "description": "编写Q4项目总结报告",
    "category_id": 1,
    "priority": 2,
    "status": "pending",
    "due_time": "2024-12-31T23:59:59Z",
    "is_deleted": false,
    "completed_at": null,
    "created_at": "2024-12-01T10:00:00Z",
    "updated_at": "2024-12-01T10:00:00Z",
    "category": {
      "id": 1,
      "name": "默认",
      "color": "#1890ff"
    }
  }
}
```

### 2.2 获取任务列表

**GET** `/api/tasks`

> 需要认证

**请求参数 (Query)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| status | string | 否 | 筛选状态：all/pending/completed/deleted，默认显示未删除 |
| category_id | uint | 否 | 按分类筛选 |
| priority | int | 否 | 按优先级筛选（0-3） |
| time_range | string | 否 | 时间范围：today/week/month |
| start_date | string | 否 | 自定义起始日期 |
| end_date | string | 否 | 自定义结束日期 |
| sort_by | string | 否 | 排序字段：created_at(默认)/due_time/priority |
| sort_order | string | 否 | 排序方向：asc/desc |
| search | string | 否 | 按标题关键词搜索 |
| page | int | 否 | 页码，默认1 |
| page_size | int | 否 | 每页数量，默认20，最大100 |

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "tasks": [...],
    "total": 50,
    "page": 1,
    "page_size": 20
  }
}
```

### 2.3 获取任务详情

**GET** `/api/tasks/:id`

> 需要认证

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "id": 1,
    "title": "完成项目报告",
    "description": "...",
    "category": {...},
    "reminders": [...],
    "repeat_rule": {...}
  }
}
```

### 2.4 更新任务

**PUT** `/api/tasks/:id`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 否 | 任务标题 |
| description | string | 否 | 任务描述 |
| category_id | uint | 否 | 分类ID |
| priority | int | 否 | 优先级 |
| due_time | string | 否 | 截止时间 |
| status | string | 否 | 状态：pending/completed |

### 2.5 删除任务（软删除）

**DELETE** `/api/tasks/:id`

> 需要认证

### 2.6 完成任务

**PUT** `/api/tasks/:id/complete`

> 需要认证

自动设置状态为 completed 并记录完成时间。

### 2.7 恢复任务

**PUT** `/api/tasks/:id/restore`

> 需要认证

已删除任务恢复为未删除状态；已完成任务恢复为待完成状态。

---

## 3. 分类模块

### 3.1 创建分类

**POST** `/api/categories`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 是 | 分类名称，1-20字符，不可重复 |
| color | string | 是 | 分类颜色，如 "#ff4d4f" |

### 3.2 获取分类列表

**GET** `/api/categories`

> 需要认证

返回当前用户的所有分类，默认分类排在最前。

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "id": 1,
      "user_id": 1,
      "name": "默认",
      "color": "#1890ff",
      "is_default": true,
      "created_at": "2024-12-01T10:00:00Z",
      "updated_at": "2024-12-01T10:00:00Z"
    }
  ]
}
```

### 3.3 更新分类

**PUT** `/api/categories/:id`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| name | string | 否 | 分类名称 |
| color | string | 否 | 分类颜色 |

默认分类不可编辑。

### 3.4 删除分类

**DELETE** `/api/categories/:id`

> 需要认证

删除后，该分类下的任务自动归入"默认"分类。默认分类不可删除。

---

## 4. 提醒模块

### 4.1 为任务添加提醒

**POST** `/api/tasks/:id/reminders`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| remind_time | string | 是 | 提醒时间，ISO 8601格式 |

每个任务最多3个提醒。

### 4.2 获取任务的提醒列表

**GET** `/api/tasks/:id/reminders`

> 需要认证

### 4.3 更新提醒

**PUT** `/api/reminders/:id`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| remind_time | string | 否 | 提醒时间 |
| status | string | 否 | 状态：pending/fired/ignored |

### 4.4 删除提醒

**DELETE** `/api/reminders/:id`

> 需要认证

### 4.5 获取待触发提醒列表

**GET** `/api/reminders/pending`

> 需要认证

返回当前用户所有已到时间但尚未触发的提醒。

---

## 5. 统计模块

### 5.1 总览统计

**GET** `/api/stats/overview`

> 需要认证

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "total_tasks": 100,
    "completed_tasks": 60,
    "pending_tasks": 40,
    "overdue_tasks": 5,
    "completion_rate": 60.0,
    "today_completed": 3,
    "today_created": 5,
    "week_completed": 15,
    "month_completed": 45
  }
}
```

### 5.2 分类统计

**GET** `/api/stats/category`

> 需要认证

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "category_id": 1,
      "category_name": "工作",
      "category_color": "#1890ff",
      "total_tasks": 30,
      "completed_tasks": 20,
      "completion_rate": 66.67
    }
  ]
}
```

### 5.3 时间趋势统计

**GET** `/api/stats/trend`

> 需要认证

**请求参数 (Query)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| days | int | 否 | 统计天数，默认7，最大90 |

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "date": "2024-12-01",
      "completed_count": 5,
      "created_count": 3
    }
  ]
}
```

### 5.4 优先级统计

**GET** `/api/stats/priority`

> 需要认证

**响应示例**:

```json
{
  "code": 0,
  "message": "success",
  "data": [
    {
      "priority": 0,
      "priority_name": "紧急",
      "total_tasks": 10,
      "completed_tasks": 8,
      "completion_rate": 80.0
    }
  ]
}
```

---

## 6. 重复任务模块

### 6.1 设置重复规则

**POST** `/api/tasks/:id/repeat`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| repeat_type | string | 是 | 重复类型：daily/weekly/monthly/custom |
| repeat_config | string | 否 | JSON格式配置（见下方说明） |

**repeat_config 说明**:

- daily: `{}`（无需额外配置）
- weekly: `{"weekdays": [1, 3, 5]}`（周一、周三、周五）
- monthly: `{"day_of_month": 15}`（每月15号）
- custom: `{"interval": 2, "unit": "day"}`（每隔2天）

### 6.2 更新重复规则

**PUT** `/api/repeat-rules/:id`

> 需要认证

**请求参数 (Body)**:

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| repeat_type | string | 否 | 重复类型 |
| repeat_config | string | 否 | 配置 |
| is_active | bool | 否 | 是否激活 |

### 6.3 删除重复规则

**DELETE** `/api/repeat-rules/:id`

> 需要认证

---

## 7. 健康检查

**GET** `/health`

> 无需认证

**响应示例**:

```json
{
  "status": "ok"
}
```

---

## 8. 数据模型

### 优先级定义

| 值 | 名称 | 颜色 |
|----|------|------|
| 0 | 紧急 (P0) | 红色 |
| 1 | 高优先级 (P1) | 橙色 |
| 2 | 普通 (P2) | 蓝色（默认） |
| 3 | 低优先级 (P3) | 灰色 |

### 任务状态

| 值 | 说明 |
|----|------|
| pending | 待完成 |
| completed | 已完成 |

### 提醒状态

| 值 | 说明 |
|----|------|
| pending | 未触发 |
| fired | 已触发 |
| ignored | 已忽略 |
