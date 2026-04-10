# DrawWord

一个用于验证“用户自己画图记单词”是否更有效的 Web MVP。
当前版本已经包含：后端 API、MySQL 表结构、学习页、复习页、单词列表页，以及本地运行说明。

## MVP 功能

- 学习页
  - 输入英文单词
  - 在 canvas 上手绘联想图
  - 只有输入单词并至少绘制一次后才能保存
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
└─ server
   ├─ .env.example
   ├─ cmd\api\main.go
   ├─ go.mod
   ├─ go.sum
   ├─ internal
   │  ├─ card
   │  ├─ config
   │  ├─ db
   │  ├─ review
   │  └─ router
   └─ migrations\001_init.sql
```

## 依赖服务

当前项目直接复用你已经在 Docker 中运行的 MySQL 容器，不再为项目单独创建 MySQL 容器，也不再单独维护数据库 compose。

后端默认按下面这组本地连接配置工作：

```ini
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=123456
DB_NAME=drawword
```

当前 MVP 不依赖 Redis 和 RabbitMQ，所以虽然你的机器里已经有它们，也不接入当前项目。

应用启动时会自动执行 `server/migrations/001_init.sql`，创建以下表：

- `cards`
- `review_logs`

## 后端启动

在终端 1 中执行：

```powershell
cd F:\DrawWord\server
Copy-Item .env.example .env
```

如果你沿用当前本地 MySQL 配置，`.env` 不需要再改。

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
2. 输入一个英文单词，在画板上画图后点击保存
3. 打开 `http://localhost:5173/cards`，确认卡片已出现
4. 把数据库中的 `next_review` 改成今天，或者等到第二天
5. 打开 `http://localhost:5173/review`
6. 先看图回忆，再点“显示答案”，最后提交自评

## API 概览

- `GET /api/health`
- `POST /api/cards`
- `GET /api/cards`
- `GET /api/cards/:id`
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

复习评分：

```json
{
  "rating": "known"
}
```
