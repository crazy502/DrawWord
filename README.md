# SketchRecall

Draw to remember. Recall from your own sketches.

A web MVP for testing whether drawing your own memory cues helps vocabulary recall better than traditional flashcards.

SketchRecall 是一个用于验证“用户自己画图记单词”是否比普通背单词更有效的 Web MVP。它不是让用户看现成图片记单词，而是让用户先输入单词，再自己画出理解中的图像，把“主动生成记忆线索”作为学习过程的一部分。

## Why SketchRecall

大多数背单词工具依赖现成词卡、图片或被动重复记忆。SketchRecall 的核心假设是：当用户亲手把单词转化成图像时，会形成更强的个人记忆线索，从而提升后续回忆效率。

和传统 flashcards 相比，SketchRecall 更强调主动绘制建立线索，而不是被动浏览和记忆现成内容。

## Core Highlights

- 用户自己画图，而不是看系统提供的配图。
- 复习时先只看自己画的图，再尝试回忆单词，最后自评认识程度。
- 使用轻量、可解释的复习调度规则，适合快速验证产品假设。
- 内置本地词书和今日推荐单词，降低开始学习的门槛。
- 前后端分离，代码结构清晰，便于继续扩展。

## Current Status

当前版本已经完成一个可本地运行的 MVP 闭环：

- 学习页：输入单词、画图、撤回、重做、清空、保存。
- 今日推荐：从本地词书中随机推荐尚未创建卡片的单词。
- 复习页：先看图、再显示答案、再进行三档自评。
- 单词列表页：查看已保存的卡片内容。
- 后端：已实现卡片保存、推荐词、复习调度等核心接口。

## Screenshots

### Learn Page

![Learn Page](./docs/screenshots/learn-page.png)

### Review Page

![Review Page](./docs/screenshots/review-page.png)

### Card List

![Card List](./docs/screenshots/card-list.png)

## Tech Stack

- Frontend: Vue 3 + Vite
- Backend: Go + Gin
- Database: MySQL
- Architecture: 前后端分离
- Wordbook: 本地 JSON 词书

## Features

### 学习页

- 输入英文单词
- 在 canvas 画板上手绘联想图
- 支持按笔画撤回、重做、清空
- 只有“单词非空 + 至少一笔有效绘制”时才允许保存
- 支持今日推荐单词，点击后自动填入输入框

### 复习页

- 默认只显示用户之前画的图
- 点击“显示答案”后再显示单词
- 支持“认识 / 模糊 / 不认识”三档自评

### 单词列表页

- 查看所有已保存卡片
- 展示单词、图片、创建时间、下次复习时间

## Review Scheduling Rules

- 新建单词后：`interval = 1`，`next_review = 明天`
- `known`：`interval = interval * 2`
- `vague`：`interval = interval + 1`
- `unknown`：`interval = 1`
- 更新后：`next_review = 今天 + interval 天`

## Project Structure

```text
.
├─ README.md
├─ .gitignore
├─ client
│  ├─ index.html
│  ├─ package.json
│  ├─ vite.config.js
│  └─ src
│     ├─ api
│     ├─ components
│     ├─ router
│     ├─ views
│     ├─ App.vue
│     ├─ main.js
│     └─ style.css
└─ server
   ├─ .env.example
   ├─ cmd/api/main.go
   ├─ data/wordbooks/english-word-list-total.csv
   ├─ data/wordbooks/starter.json
   ├─ go.mod
   ├─ go.sum
   ├─ internal
   │  ├─ card
   │  ├─ config
   │  ├─ db
   │  ├─ review
   │  ├─ router
   │  └─ wordbook
   └─ migrations/001_init.sql
```

## Wordbook

- `server/data/wordbooks/english-word-list-total.csv`
  - 原始素材文件
  - 用于整理和筛选可用词书内容
  - 不参与运行时读取
- `server/data/wordbooks/starter.json`
  - 运行时词书
  - 后端启动后只读取 `server/data/wordbooks/*.json`

当前“今日推荐单词”逻辑：

1. 从本地运行时词书中读取候选词。
2. 过滤掉数据库中已经创建过卡片的单词。
3. 从剩余词中随机返回 `count` 个结果。
4. 同一次返回中不重复。

## Quick Start

### Prerequisites

- Go 1.24+
- Node.js 20+
- MySQL 8.0+

### Database

后端默认按下面这组本地连接配置工作：

```ini
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=123456
DB_NAME=drawword
```

应用启动时会自动执行 `server/migrations/001_init.sql`，创建以下表：

- `cards`
- `review_logs`

### Start Backend

在仓库根目录执行：

```powershell
cd server
Copy-Item .env.example .env
go mod tidy
go run ./cmd/api
```

后端默认地址：`http://localhost:8080`

### Start Frontend

在另一个终端中执行：

```powershell
cd client
npm install
npm run dev
```

前端默认地址：`http://localhost:5173`

开发模式下，Vite 已将 `/api` 代理到 `http://localhost:8080`，无需额外配置前端 API 地址。

## Verification Flow

1. 打开 `http://localhost:5173/learn`
2. 确认页面展示“今日推荐单词”
3. 点击一个推荐词，输入框应自动填入
4. 如果画板已有内容，再点击推荐词，应弹出确认
5. 在画板上绘制后保存卡片
6. 打开 `http://localhost:5173/cards`，确认卡片已出现
7. 将数据库中的 `next_review` 改为今天，或等待到第二天
8. 打开 `http://localhost:5173/review`
9. 先看图回忆，再点“显示答案”，最后提交自评

## API Overview

- `GET /api/health`
- `POST /api/cards`
- `GET /api/cards`
- `GET /api/cards/:id`
- `GET /api/wordbooks/today?count=5`
- `GET /api/reviews/next`
- `GET /api/reviews/:id/answer`
- `POST /api/reviews/:id/grade`

## Request Examples

创建卡片：

```json
{
  "word": "apple",
  "imageData": "<纯 base64 内容，不包含 data:image/png;base64, 前缀>",
  "strokeCount": 3
}
```

获取今日推荐：

```json
{
  "words": [
    {
      "word": "banana",
      "level": "starter",
      "drawable_score": 1
    },
    {
      "word": "dog",
      "level": "starter",
      "drawable_score": 1
    }
  ]
}
```

复习评分：

```json
{
  "rating": "known"
}
```

## Done / Next

### 当前已完成

- 学习、保存、复习、列表三页完整闭环
- 本地词书与今日推荐单词
- 复习调度规则与最必要核心业务测试
- 学习页画板的撤回、重做、清空与保存校验

### 下一步计划

- 补充真实页面截图
- 扩展更多适合“自绘记忆”的词书内容
- 继续完善学习页与复习页的交互细节
- 补充更多围绕核心业务规则的测试
