# 笔记系统需求文档

> 版本: v1.0
> 更新日期: 2026-05-24

---

## 目录

- [1. 项目概述](#1-项目概述)
- [2. 用户认证](#2-用户认证)
- [3. 笔记管理](#3-笔记管理)
- [4. 标签管理](#4-标签管理)
- [5. 数据隔离](#5-数据隔离)
- [6. 数据库设计](#6-数据库设计)
- [7. API 设计](#7-api-设计)
- [8. 前端页面设计](#8-前端页面设计)
- [9. 技术方案](#9-技术方案)
- [10. 非功能性需求](#10-非功能性需求)

---

## 1. 项目概述

### 1.1 项目背景

基于现有 Go + Gin + SQLite 技术栈，构建一个支持多用户的在线笔记系统。用户通过外部 Account 服务（`https://account.takemeto.icu`）的 OAuth 2.0 协议进行登录认证，每个用户的笔记数据彼此隔离。

### 1.2 核心功能

| 模块 | 功能 |
|------|------|
| 用户认证 | 通过 Account 服务 OAuth 2.0 授权码流程登录/登出 |
| 笔记管理 | 创建、编辑、删除、查看笔记列表、查看笔记详情 |
| 标签管理 | 为笔记分配/移除标签，按标签筛选笔记 |

### 1.3 用户角色

本系统不区分管理员和普通用户，所有登录用户权限一致，仅能操作自己的笔记数据。

---

## 2. 用户认证

### 2.1 OAuth 2.0 授权码流程

```
用户浏览器                    笔记系统后端                Account 服务
    |                            |                          |
    |-- GET /api/auth/login ---->|                          |
    |                            |-- 重定向到授权页面 ------>|
    |<- 302 到 Account 登录页 ---|                          |
    |                                                       |
    |-- 用户在 Account 服务登录并授权 ---------------------->|
    |                                                       |
    |<- 302 ?code={code}&state={state} --------------------|
    |                                                       |
    |-- GET /api/auth/callback?code=xxx&state=xxx -------->|
    |                            |-- POST /oauth/token ---->|
    |                            |<-- {access_token} -------|
    |                            |-- GET /oauth/userinfo -->|
    |                            |<-- {sub, username} ------|
    |                            |  设置 session            |
    |<-- 302 到笔记首页 ----------|                          |
```

### 2.2 认证流程说明

1. **发起登录**: 用户点击"登录"按钮，前端跳转到 `/api/auth/login`
2. **重定向授权**: 后端构造 OAuth 授权 URL，302 重定向到 Account 服务
3. **用户授权**: 用户在 Account 服务页面登录并确认授权
4. **接收回调**: Account 服务携带 `code` 和 `state` 回调到 `/api/auth/callback`
5. **换取 Token**: 后端用 `code` 向 Account 服务换取 `access_token`
6. **获取用户信息**: 后端用 `access_token` 调用 `/oauth/userinfo` 获取用户身份
7. **建立会话**: 后端将用户信息存入 Server-Side Session，重定向到笔记首页

### 2.3 Token 管理

| 属性 | Access Token | Refresh Token |
|------|-------------|---------------|
| 格式 | JWT | 随机字符串 |
| 有效期 | 1 小时 | 30 天 |
| 存储位置 | 服务端 Session | 服务端 Session |
| 刷新策略 | 过期前由后端自动使用 Refresh Token 刷新 | 每次刷新后更换新值 |

### 2.4 登出

用户点击"登出"时，后端清除 Session，前端跳转到登录页。

### 2.5 前置条件

使用本系统前，需在 Account 服务注册一个 OAuth 应用，获取 `client_id` 和 `client_secret`，并配置回调地址（如 `http://localhost:8080/api/auth/callback`）。

---

## 3. 笔记管理

### 3.1 笔记属性

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string (UUID) | 笔记唯一标识 |
| `user_id` | string (UUID) | 所属用户 ID（对应 Account 服务的 `sub`） |
| `title` | string | 笔记标题，必填，1-200 字符 |
| `content` | string | 笔记正文，支持 Markdown |
| `tags` | []Tag | 关联的标签列表 |
| `created_at` | datetime | 创建时间 |
| `updated_at` | datetime | 最后更新时间 |

### 3.2 功能列表

| 功能 | 说明 |
|------|------|
| 创建笔记 | 填写标题和正文，可选关联已有标签或创建新标签 |
| 编辑笔记 | 修改标题、正文、标签关联 |
| 删除笔记 | 软删除（标记删除），可恢复 |
| 笔记列表 | 分页展示当前用户的笔记，支持按标签筛选、关键词搜索 |
| 笔记详情 | 展示单条笔记的完整内容 |

### 3.3 笔记列表

- 默认按 `updated_at` 倒序排列
- 支持分页（每页 20 条）
- 支持按标签筛选：展示包含指定标签的笔记
- 支持关键词搜索：在标题和正文中模糊匹配
- 列表项展示：标题、摘要（正文前 100 字）、标签、更新时间

---

## 4. 标签管理

### 4.1 标签属性

| 字段 | 类型 | 说明 |
|------|------|------|
| `id` | string (UUID) | 标签唯一标识 |
| `user_id` | string (UUID) | 所属用户 ID |
| `name` | string | 标签名称，1-50 字符，同一用户下唯一 |
| `color` | string | 标签颜色（十六进制），可选，默认为 `#3B82F6` |
| `created_at` | datetime | 创建时间 |

### 4.2 功能列表

| 功能 | 说明 |
|------|------|
| 创建标签 | 输入标签名称，可选设置颜色 |
| 编辑标签 | 修改标签名称或颜色 |
| 删除标签 | 删除标签，同时解除该标签与所有笔记的关联 |
| 标签列表 | 展示当前用户的所有标签，显示每个标签下的笔记数量 |

### 4.3 笔记与标签的关联

- 一条笔记可关联**多个**标签
- 一个标签可被**多条**笔记使用
- 多对多关系，通过中间表维护
- 创建/编辑笔记时可选择已有标签或即时创建新标签

---

## 5. 数据隔离

### 5.1 隔离原则

所有笔记和标签数据以 `user_id`（Account 服务的 `sub` 字段）作为租户标识进行隔离：

- 用户只能查看、编辑、删除**自己**的笔记
- 用户只能管理**自己**的标签
- 所有 API 从 Session 中获取当前用户身份，后端强制以 `user_id` 过滤数据
- 前端不依赖任何隐藏的用户 ID 参数，所有数据范围由后端 Session 决定

### 5.2 实现方式

- 后端中间件从 Session 中提取 `user_id`
- 所有数据库查询自动追加 `WHERE user_id = ?` 条件
- API 路径中不暴露 `user_id`，杜绝水平越权

---

## 6. 数据库设计

### 6.1 表结构

#### notes 笔记表

```sql
CREATE TABLE notes (
    id          TEXT PRIMARY KEY,          -- UUID
    user_id     TEXT NOT NULL,             -- 用户 ID (Account sub)
    title       TEXT NOT NULL,             -- 标题
    content     TEXT NOT NULL DEFAULT '',  -- 正文 (Markdown)
    deleted_at  DATETIME,                  -- 软删除时间 (NULL=未删除)
    created_at  DATETIME NOT NULL,
    updated_at  DATETIME NOT NULL
);

CREATE INDEX idx_notes_user_id ON notes(user_id);
CREATE INDEX idx_notes_user_updated ON notes(user_id, updated_at DESC);
CREATE INDEX idx_notes_user_deleted ON notes(user_id, deleted_at);
```

#### tags 标签表

```sql
CREATE TABLE tags (
    id          TEXT PRIMARY KEY,          -- UUID
    user_id     TEXT NOT NULL,             -- 用户 ID
    name        TEXT NOT NULL,             -- 标签名
    color       TEXT NOT NULL DEFAULT '#3B82F6', -- 颜色
    created_at  DATETIME NOT NULL
);

CREATE UNIQUE INDEX idx_tags_user_name ON tags(user_id, name);
CREATE INDEX idx_tags_user_id ON tags(user_id);
```

#### note_tags 笔记-标签关联表

```sql
CREATE TABLE note_tags (
    note_id  TEXT NOT NULL,
    tag_id   TEXT NOT NULL,
    PRIMARY KEY (note_id, tag_id),
    FOREIGN KEY (note_id) REFERENCES notes(id) ON DELETE CASCADE,
    FOREIGN KEY (tag_id)  REFERENCES tags(id)  ON DELETE CASCADE
);

CREATE INDEX idx_note_tags_tag_id ON note_tags(tag_id);
```

### 6.2 ER 图

```
┌──────────┐       ┌──────────────┐       ┌──────────┐
│  notes   │       │  note_tags   │       │   tags   │
├──────────┤       ├──────────────┤       ├──────────┤
│ id (PK)  │──1:N──│ note_id (FK) │       │ id (PK)  │
│ user_id  │       │ tag_id  (FK) │──N:1──│ user_id  │
│ title    │       └──────────────┘       │ name     │
│ content  │                              │ color    │
│ deleted  │                              │ created  │
│ created  │                              └──────────┘
│ updated  │
└──────────┘
```

---

## 7. API 设计

> 认证接口除外，所有 API 需要登录态（Session 认证）。
> 未登录访问返回 `401`。

### 7.1 响应格式

沿用现有项目的统一响应格式：

```json
{
	"code": 0,
	"msg": "ok",
	"data": {}
}
```

### 7.2 认证接口

#### GET /api/auth/login

发起 OAuth 登录，302 重定向到 Account 服务授权页。

**查询参数**: 无

**响应**: 302 Redirect

#### GET /api/auth/callback

OAuth 回调处理。

**查询参数**:

| 参数 | 类型 | 说明 |
|------|------|------|
| `code` | string | 授权码 |
| `state` | string | 防 CSRF 随机串 |

**成功响应**: 302 重定向到首页

**错误响应**: `401` `{"code": 2001, "msg": "授权失败"}`

#### POST /api/auth/logout

登出，清除 Session。

**成功响应**: `{"code": 0, "msg": "已登出"}`

#### GET /api/auth/me

获取当前登录用户信息。

**成功响应**:

```json
{
	"code": 0,
	"msg": "ok",
	"data": {
		"id": "550e8400-...",
		"username": "alice"
	}
}
```

### 7.3 笔记接口

#### GET /api/notes

获取当前用户的笔记列表。

**查询参数**:

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `page` | int | 1 | 页码 |
| `page_size` | int | 20 | 每页条数（最大 100） |
| `tag_id` | string | - | 按标签筛选 |
| `keyword` | string | - | 关键词搜索（匹配标题和正文） |

**成功响应**:

```json
{
	"code": 0,
	"msg": "ok",
	"data": {
		"items": [
			{
				"id": "note-uuid",
				"title": "我的笔记",
				"summary": "正文前 100 字...",
				"tags": [
					{ "id": "tag-uuid", "name": "工作", "color": "#3B82F6" }
				],
				"created_at": "2026-05-24T10:00:00Z",
				"updated_at": "2026-05-24T10:00:00Z"
			}
		],
		"total": 42,
		"page": 1,
		"page_size": 20
	}
}
```

#### POST /api/notes

创建笔记。

**请求体**:

```json
{
	"title": "笔记标题",
	"content": "Markdown 正文...",
	"tag_ids": ["tag-uuid-1", "tag-uuid-2"]
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `title` | string | 是 | 标题，1-200 字符 |
| `content` | string | 否 | 正文，默认为空 |
| `tag_ids` | []string | 否 | 关联的标签 ID 列表 |

**成功响应** `201`:

```json
{
	"code": 0,
	"msg": "创建成功",
	"data": {
		"id": "note-uuid",
		"title": "笔记标题",
		"content": "Markdown 正文...",
		"tags": [{ "id": "tag-uuid", "name": "工作", "color": "#3B82F6" }],
		"created_at": "2026-05-24T10:00:00Z",
		"updated_at": "2026-05-24T10:00:00Z"
	}
}
```

#### GET /api/notes/:id

获取笔记详情。

**成功响应**:

```json
{
	"code": 0,
	"msg": "ok",
	"data": {
		"id": "note-uuid",
		"title": "我的笔记",
		"content": "完整 Markdown 正文...",
		"tags": [{ "id": "tag-uuid", "name": "工作", "color": "#3B82F6" }],
		"created_at": "2026-05-24T10:00:00Z",
		"updated_at": "2026-05-24T10:00:00Z"
	}
}
```

**错误**: `404` 笔记不存在或无权限

#### PUT /api/notes/:id

编辑笔记。

**请求体**（全量替换）:

```json
{
	"title": "新标题",
	"content": "新正文",
	"tag_ids": ["tag-uuid-1"]
}
```

**成功响应**: 返回更新后的完整笔记

#### DELETE /api/notes/:id

删除笔记（软删除）。

**成功响应**: `{"code": 0, "msg": "已删除"}`

#### POST /api/notes/:id/restore

恢复已删除的笔记。

**成功响应**: `{"code": 0, "msg": "已恢复"}`

### 7.4 标签接口

#### GET /api/tags

获取当前用户的标签列表。

**查询参数**:

| 参数 | 类型 | 默认值 | 说明 |
|------|------|--------|------|
| `with_count` | bool | false | 是否返回每个标签下的笔记数量 |

**成功响应**:

```json
{
	"code": 0,
	"msg": "ok",
	"data": [
		{
			"id": "tag-uuid",
			"name": "工作",
			"color": "#3B82F6",
			"note_count": 12,
			"created_at": "2026-05-24T10:00:00Z"
		}
	]
}
```

#### POST /api/tags

创建标签。

**请求体**:

```json
{
	"name": "工作",
	"color": "#EF4444"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `name` | string | 是 | 标签名，1-50 字符 |
| `color` | string | 否 | 颜色，默认 `#3B82F6` |

**成功响应** `201`:

```json
{
	"code": 0,
	"msg": "创建成功",
	"data": { "id": "tag-uuid", "name": "工作", "color": "#EF4444", "created_at": "..." }
}
```

**错误**: `400` 标签名已存在

#### PUT /api/tags/:id

编辑标签。

**请求体**（部分更新）:

```json
{
	"name": "新名称",
	"color": "#10B981"
}
```

**成功响应**: 返回更新后的标签

#### DELETE /api/tags/:id

删除标签，同时解除所有关联。

**成功响应**: `{"code": 0, "msg": "已删除"}`

---

## 8. 前端页面设计

### 8.1 页面结构

采用 SPA 单页应用，所有页面在一个 HTML 中通过前端路由切换。

```
┌─────────────────────────────────────────┐
│  Header                                 │
│  [Logo]  [笔记]        [用户名] [登出]   │
├─────────────────────────────────────────┤
│                  │                      │
│   侧边栏         │     内容区           │
│   ┌──────────┐  │                      │
│   │ 全部笔记  │  │   笔记列表 / 编辑器   │
│   │ 已删除    │  │                      │
│   │ ──────── │  │                      │
│   │ 标签管理  │  │                      │
│   │ • 工作   │  │                      │
│   │ • 个人   │  │                      │
│   │ • 学习   │  │                      │
│   │ + 新建   │  │                      │
│   └──────────┘  │                      │
│                  │                      │
└─────────────────────────────────────────┘
```

### 8.2 页面清单

| 路由 | 页面 | 说明 |
|------|------|------|
| `/` | 笔记列表 | 默认展示全部笔记，支持分页、搜索、标签筛选 |
| `/notes/new` | 新建笔记 | Markdown 编辑器 |
| `/notes/:id` | 笔记详情/编辑 | 展示笔记内容，点击编辑进入编辑模式 |
| `/trash` | 回收站 | 展示已删除的笔记，支持恢复 |

### 8.3 组件说明

#### 笔记列表页

- 顶部搜索框：输入关键词实时筛选
- 笔记卡片列表：每张卡片展示标题、摘要、标签、更新时间
- 点击标签可快速筛选
- 底部分页器
- 浮动"新建笔记"按钮（右下角）

#### 笔记编辑器

- 标题输入框（顶部）
- 标签选择器：下拉多选已有标签，支持输入新标签名即时创建
- Markdown 编辑器 + 实时预览（左右分栏或切换模式）
- 底部操作栏：保存、取消

#### 标签管理弹窗

- 从侧边栏"标签管理"进入
- 列表展示所有标签及颜色
- 支持编辑名称/颜色、删除（确认弹窗）
- 创建新标签表单

### 8.4 未登录状态

所有页面在检测到未登录时，展示登录引导页，包含"通过 Account 登录"按钮。

---

## 9. 技术方案

### 9.1 整体架构

```
┌──────────────┐     ┌──────────────────┐     ┌──────────────┐
│  SPA 前端     │────▶│  Go/Gin 后端     │────▶│  SQLite DB   │
│  (内嵌)       │     │                  │     │  (data/*.db) │
└──────────────┘     │  Session 管理     │     └──────────────┘
                     │  OAuth Client     │
                     └───────┬──────────┘
                             │
                             ▼
                     ┌──────────────┐
                     │ Account 服务  │
                     │ OAuth 2.0    │
                     │ Provider     │
                     └──────────────┘
```

### 9.2 后端技术栈

| 组件 | 选型 | 说明 |
|------|------|------|
| Web 框架 | Gin | 现有项目已使用 |
| ORM | GORM | 现有项目已使用 |
| 数据库 | SQLite | 现有项目已使用 |
| Session | gorilla/sessions (CookieStore) | 现有项目已使用，存储用户身份信息 |
| UUID | google/uuid | 现有项目已依赖 |
| HTTP 客户端 | net/http | 标准库，调用 Account 服务 API |

### 9.3 代码结构调整

现有项目模板基础上，新增/修改以下文件：

```
note/
├── main.go
├── embed.go
├── config.toml             # [新增] 项目配置文件（gitignore，不提交）
├── config.toml.example     # [新增] 配置文件示例（提交到仓库）
├── config/
│   └── config.go           # [新增] 配置加载模块（读取 config.toml）
├── object/
│   ├── database.go        # [修改] 新增模型 AutoMigrate
│   └── models.go          # [新增] Note, Tag, NoteTag 模型定义
├── router/
│   └── default.go         # [修改] 新增路由注册
├── service/
│   ├── response.go        # [保留]
│   ├── auth.go            # [新增] OAuth 登录/回调/登出/获取用户
│   ├── note.go            # [新增] 笔记 CRUD
│   └── tag.go             # [新增] 标签 CRUD
├── middleware/
│   └── auth.go            # [新增] Session 鉴权中间件
├── web/                   # [修改] 前端页面重构
│   ├── index.html
│   ├── css/
│   │   └── style.css
│   └── js/
│       └── app.js
└── docs/
    ├── 账户系统文档.md
    └── 笔记系统需求文档.md
```

### 9.4 GORM 模型定义

```go
type Note struct {
	ID        string     `gorm:"primaryKey" json:"id"`
	UserID    string     `gorm:"not null;index" json:"user_id"`
	Title     string     `gorm:"not null" json:"title"`
	Content   string     `gorm:"not null;default:''" json:"content"`
	DeletedAt *time.Time `gorm:"index" json:"deleted_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Tags      []Tag      `gorm:"many2many:note_tags" json:"tags,omitempty"`
}

type Tag struct {
	ID        string    `gorm:"primaryKey" json:"id"`
	UserID    string    `gorm:"not null;uniqueIndex:idx_user_name" json:"user_id"`
	Name      string    `gorm:"not null;uniqueIndex:idx_user_name" json:"name"`
	Color     string    `gorm:"not null;default:#3B82F6" json:"color"`
	CreatedAt time.Time `json:"created_at"`
}
```

### 9.5 配置管理

项目使用 `config.toml` 文件进行配置，通过 [BurntSushi/toml](https://github.com/BurntSushi/toml) 库解析。项目提供 `config.toml.example` 示例文件，用户需复制为 `config.toml` 并修改实际值。`config.toml` 已加入 `.gitignore`，不会被提交到仓库。

**config.toml 配置项**:

| 配置键 | 类型 | 说明 | 示例 |
|--------|------|------|------|
| `[oauth]` | section | OAuth 2.0 客户端配置 | — |
| `oauth.client_id` | string | Account 服务分配的 client_id | `"app_3f7a2b"` |
| `oauth.client_secret` | string | Account 服务分配的 client_secret | `"sec_xyz789"` |
| `oauth.redirect_uri` | string | OAuth 回调地址 | `"http://localhost:8080/api/auth/callback"` |
| `oauth.auth_url` | string | 授权端点 URL | `"https://account.takemeto.icu/oauth/authorize"` |
| `oauth.token_url` | string | 令牌端点 URL | `"https://account.takemeto.icu/oauth/token"` |
| `oauth.userinfo_url` | string | 用户信息端点 URL | `"https://account.takemeto.icu/oauth/userinfo"` |
| `[session]` | section | Session 配置 | — |
| `session.secret` | string | Session 加密密钥（请修改为随机字符串） | `"change-me-to-a-secure-random-key"` |
| `[server]` | section | 服务器配置 | — |
| `server.port` | int | 服务监听端口 | `8080` |

**config.go 加载逻辑**:

```go
package config

import (
	"github.com/BurntSushi/toml"
)

type Config struct {
	OAuth   OAuthConfig   `toml:"oauth"`
	Session SessionConfig `toml:"session"`
	Server  ServerConfig  `toml:"server"`
}

type OAuthConfig struct {
	ClientID     string `toml:"client_id"`
	ClientSecret string `toml:"client_secret"`
	RedirectURI  string `toml:"redirect_uri"`
	AuthURL      string `toml:"auth_url"`
	TokenURL     string `toml:"token_url"`
	UserinfoURL  string `toml:"userinfo_url"`
}

type SessionConfig struct {
	Secret string `toml:"secret"`
}

type ServerConfig struct {
	Port int `toml:"port"`
}

func Load(path string) (*Config, error) {
	var cfg Config
	if _, err := toml.DecodeFile(path, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
```

---

## 10. 非功能性需求

### 10.1 安全性

- OAuth `state` 参数防 CSRF 攻击（随机生成，Session 校验）
- Session Cookie 设置 `HttpOnly`、`SameSite=Lax`
- Access Token 和 Refresh Token 存储在服务端 Session，不暴露给前端
- API 接口基于 `user_id` 强制鉴权，防止水平越权
- 输入校验：标题长度、标签名合法性、分页参数范围

### 10.2 性能

- 笔记列表默认分页（每页 20 条），避免全量加载
- 标签列表一次加载（数量通常有限，不翻页）
- 数据库索引覆盖常用查询字段

### 10.3 可用性

- Token 过期自动使用 Refresh Token 刷新，用户无感知
- 软删除机制，支持笔记恢复
- 前端乐观更新，提升交互体验

### 10.4 可维护性

- 代码分层：`router` → `service` → `object`（模型+DB）
- 中间件统一处理鉴权逻辑
- API 响应格式统一，错误码规范

---

## 附录 A: config.toml.example 示例文件

项目根目录提供 `config.toml.example`，用户复制为 `config.toml` 后修改：

```toml
# 笔记系统配置文件
# 复制此文件为 config.toml 并修改实际值

[oauth]
client_id     = "app_3f7a2b"
client_secret = "sec_xyz789"
redirect_uri  = "http://localhost:8080/api/auth/callback"
auth_url      = "https://account.takemeto.icu/oauth/authorize"
token_url     = "https://account.takemeto.icu/oauth/token"
userinfo_url  = "https://account.takemeto.icu/oauth/userinfo"

[session]
# 请务必修改为随机字符串
secret = "change-me-to-a-secure-random-key"

[server]
port = 8080
```

## 附录 B: Account 服务注册应用步骤

1. 管理员通过浏览器登录 `https://account.takemeto.icu`
2. 调用 `POST /api/admin/apps` 创建应用
3. 填写应用名称（如"笔记系统"）和回调地址
4. 保存返回的 `client_id` 和 `client_secret`
5. 复制 `config.toml.example` 为 `config.toml`，填入凭证
