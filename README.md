# DrawWord

一个用于验证“用户自己画图记单词”是否更有效的 Web MVP。
当前版本已经包含：学习页画板、撤回/重做、单词保存、复习流程、单词列表，以及“内置单词书 + 今日推荐单词”。

## MVP 功能

- 学习页
  - 输入英文单词
  - 在 canvas 上手绘联想图
  - 支持按笔画撤回、重做、清空画布
  - 支持今日推荐单词，点击后可自动填入输入框
- 复习页
  - 默认只显示图像
  - 点击“显示答案”后才显示单词
  - 支持“认识 / 模糊 / 不认识”三档自评
- 单词列表页
  - 查看所有已保存卡片
  - 简单展示单词、图像、下次复习日期

## 复习调度规则

- 新建单词后：`interval = 1`，`next_review = 明天`
- `known`：`interval = interval * 2`
- `vague`：`interval = interval + 1`
- `unknown`：`interval = 1`
- 更新后：`next_review = 今天 + interval天`

## 目录

```text
F:\DrawWord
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
├─ server
│  ├─ .env.example
│  ├─ cmd\api\main.go
│  ├─ data\wordbooks\english-word-list-total.csv
│  ├─ data\wordbooks\starter.json
│  ├─ go.mod
│  ├─ go.sum
│  ├─ internal
│  │  ├─ card
│  │  ├─ config
│  │  ├─ db
│  │  ├─ review
│  │  ├─ router
│  │  └─ wordbook
│  └─ migrations\001_init.sql
```

## 词书说明

- `server/data/wordbooks/english-word-list-total.csv`
  - 原始素材
  - 已迁移到后端词书目录中保存
  - 只作为词书整理来源，不参与运行时读取
- `server/data/wordbooks/starter.json`
  - 运行时词书
  - 后端启动后只读取 `server/data/wordbooks/*.json`

当前“今日推荐单词”逻辑：

1. 从本地运行时词书读取词条
2. 过滤掉数据库中已经创建过卡片的词
3. 从剩余词中随机返回 `count` 个
4. 同一次响应内不重复

## 依赖服务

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

## 后端启动

在终端 1 中执行：

```powershell
cd F:\DrawWord\server
Copy-Item .env.example .env
```

继续执行：

```powershell
go mod tidy
go run ./cmd/api
```

后端默认地址：`http://localhost:8080`

## 前端启动

在终端 2 中执行：

```powershell
cd F:\DrawWord\client
npm install
npm run dev
```

前端默认地址：`http://localhost:5173`

开发模式下，Vite 已经把 `/api` 代理到 `http://localhost:8080`，所以不需要额外配置前端 API 地址。

## 本地验证路径

1. 打开 `http://localhost:5173/learn`
2. 确认页面展示“今日推荐单词”
3. 点击一个推荐词，输入框应自动填入
4. 如果画板已有内容，再点击推荐词，应弹出确认
5. 在画板上绘图后保存卡片
6. 打开 `http://localhost:5173/cards`，确认卡片已出现
7. 把数据库中的 `next_review` 改成今天，或者等到第二天
8. 打开 `http://localhost:5173/review`
9. 先看图回忆，再点“显示答案”，最后提交自评

## API 概览

- `GET /api/health`
- `POST /api/cards`
- `GET /api/cards`
- `GET /api/cards/:id`
- `GET /api/wordbooks/today?count=5`
- `GET /api/reviews/next`
- `GET /api/reviews/:id/answer`
- `POST /api/reviews/:id/grade`

## 请求示例

创建卡片：

```json
{
  "word": "apple",
  "imageData": "<纯base64内容，不含data:image/png;base64,前缀>",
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
