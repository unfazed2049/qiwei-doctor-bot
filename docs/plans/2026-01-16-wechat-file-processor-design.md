# 微信文件自动处理系统设计文档

## 1. 项目概述

### 1.1 项目背景
开发一个跨平台（Windows/Linux）桌面应用程序，用于监听微信存储目录中的文件，自动提取文件内容（医生信息），并将提取的信息同步到飞书多维表格。

### 1.2 核心功能
1. **文件监控**：实时监听微信文件存储目录的变化（fsnotify + 防抖动）
2. **文件处理**：解压压缩包、转换文档格式、PDF转图片
3. **AI识别**：调用阿里云百炼多模态模型提取结构化信息
4. **数据同步**：将提取的信息同步到飞书多维表格（查询/新增/更新）
5. **定时备份**：按保留天数自动备份历史文件

### 1.3 关键设计决策

| 决策点 | 选择 | 原因 |
|--------|------|------|
| 文件监控方式 | fsnotify + 500ms防抖 | 平衡响应速度和稳定性 |
| 任务处理方式 | 串行处理 | 简单可靠，资源可控 |
| 文档转换方案 | Go库 | 无外部依赖 |
| 失败处理 | 标记失败，用户手动处理 | 简单直接 |
| Playground结果 | 只显示不保存 | 纯测试功能 |
| 飞书配置 | 用户配置 app_token/table_id | 灵活性高 |

---

## 2. 系统架构

### 2.1 后端目录结构

```
├── main.go                     # 应用入口
├── app.go                      # Wails 绑定
├── internal/
│   ├── config/settings.go      # 配置管理
│   ├── database/
│   │   ├── db.go               # SQLite 初始化
│   │   ├── migrations.go       # 表结构迁移
│   │   ├── settings_repo.go    # 配置存储库
│   │   └── tasks_repo.go       # 任务存储库
│   ├── watcher/watcher.go      # fsnotify + 防抖动
│   ├── processor/
│   │   ├── processor.go        # 主处理逻辑
│   │   ├── extractor.go        # 解压 zip/rar
│   │   ├── converter.go        # ppt/word -> pdf
│   │   └── pdf2image.go        # pdf -> images
│   ├── ai/bailian.go           # 阿里云百炼调用
│   ├── feishu/
│   │   ├── auth.go             # Token 管理
│   │   └── bitable.go          # 多维表格 CRUD
│   ├── task/queue.go           # 串行任务队列
│   └── backup/backup.go        # 定时备份
├── pkg/retry/retry.go          # 指数退避重试工具
└── .cache/                     # 临时文件缓存
```

### 2.2 前端目录结构

```
frontend/src/
├── App.tsx
├── pages/
│   ├── Settings.tsx            # 设置页面
│   ├── Tasks.tsx               # 任务日志
│   └── Playground.tsx          # 测试页面
├── components/
│   ├── ui/                     # shadcn/ui
│   ├── layout/                 # Sidebar, Layout
│   ├── settings/               # SettingsForm
│   ├── tasks/                  # TaskTable, TaskDetail
│   └── playground/             # FileUploader, ResultDisplay
├── hooks/
│   ├── useSettings.ts
│   └── useTasks.ts
└── types/index.ts
```

---

## 3. 数据库设计

### settings 表
```sql
CREATE TABLE settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
-- 配置项: wechat_path, backup_path, retention_days, 
-- bailian_base_url, bailian_api_key,
-- feishu_app_id, feishu_app_secret, feishu_app_token, feishu_table_id
```

### tasks 表
```sql
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,              -- UUID
    file_name TEXT NOT NULL,
    file_path TEXT NOT NULL,
    file_type TEXT NOT NULL,          -- pdf/ppt/word/zip
    status TEXT NOT NULL DEFAULT 'pending',  -- pending/processing/completed/failed
    error_message TEXT,
    extracted_data TEXT,              -- JSON
    feishu_record_id TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    duration_ms INTEGER
);
```

---

## 4. 核心流程

```
文件监控检测新文件
        ↓
检查 .done/.processing 标记 → 有则跳过
        ↓
创建 .processing + 数据库任务记录
        ↓
判断文件类型
   ├── ZIP/RAR → 解压到 .cache → 遍历文件
   ├── PPT/Word → 转PDF
   └── PDF → 直接处理
        ↓
PDF 转图片 (存到 .cache)
        ↓
调用阿里云百炼多模态模型 (批量图片)
        ↓
解析提取字段 (姓名必须存在)
        ↓
飞书查询是否存在该姓名
   ├── 不存在 → 创建新记录
   └── 存在 → 更新现有记录
        ↓
更新状态 completed + 创建 .done + 清理缓存 + 发送事件
```

---

## 5. 外部API集成

### 5.1 阿里云百炼
- Base URL: `https://dashscope.aliyuncs.com/compatible-mode/v1`
- 模型: `qwen-vl-plus`
- 格式: OpenAI 兼容，支持 base64 图片
- 重试: 3次，指数退避 (1s, 2s, 4s)

### 5.2 飞书多维表格

| 操作 | API |
|------|-----|
| 获取Token | `POST /open-apis/auth/v3/tenant_access_token/internal` |
| 查询记录 | `POST /open-apis/bitable/v1/apps/:app_token/tables/:table_id/records/search` |
| 创建记录 | `POST /open-apis/bitable/v1/apps/:app_token/tables/:table_id/records` |
| 更新记录 | `PUT /open-apis/bitable/v1/apps/:app_token/tables/:table_id/records/:record_id` |

---

## 6. 前端页面

### 设置页面 (/settings)
- **文件配置**: 微信路径、备份路径、保留天数
- **阿里云百炼**: Base URL、API Key
- **飞书配置**: App ID、App Secret、App Token、Table ID
- **操作**: 保存设置、清理缓存

### 任务日志 (/tasks)
- 表格显示: 处理时间、文件名、类型、状态、时长
- 状态筛选、定时轮询 (5秒)
- 点击查看提取详情

### Playground (/playground)
- 左侧: 文件上传区 (拖拽/选择)
- 右侧: 提取结果展示
- 只显示不保存

---

## 7. Go 依赖库

| 功能 | 库 |
|------|-----|
| PDF转图片 | `github.com/gen2brain/go-fitz` |
| Office处理 | `github.com/unidoc/unioffice` |
| ZIP解压 | `archive/zip` (标准库) |
| RAR解压 | `github.com/nwaples/rardecode` |
| SQLite | `github.com/mattn/go-sqlite3` |
| 文件监控 | `github.com/fsnotify/fsnotify` |
| UUID | `github.com/google/uuid` |

---

## 8. 实现计划

| Phase | 内容 | 预计时间 |
|-------|------|---------|
| 1 | 数据库、配置管理、前端路由、设置页面 | 2-3天 |
| 2 | 文件监控、解压转换、PDF转图片、任务队列 | 3-4天 |
| 3 | 百炼API、飞书API、重试机制 | 2-3天 |
| 4 | 任务日志页、Playground页、事件通知 | 2天 |
| 5 | 定时备份、清理缓存、错误处理优化 | 1-2天 |

**总计: 约 10-14 天**

---

## 9. Prompt 模板

```
以下是同一个人的多张图片，请整合所有图片中的信息，提取并总结出统一的结果：
需要提取的字段及限定范围：
1. 姓名：该人员的姓名（多张图片不一致时以最清晰的为准）
2. 工作单位：该人员的医院名称（格式为"某某医院"，无则填"无"）
3. 科室：该人员的科室名称（格式为"某某科"，无则填"无"）
4. 职称：仅从"主任医师、副主任医师、主治医师、医师、医士"中选择
5. 职务类别：仅从"教授、副教授、博士、博士后、主任、副主任、博士生导师"中选择
6. 身份证：该人员的身份证
7. 银行卡号：该人员的银行卡号
8. 银行类型：该银行卡的银行类型
9. 电话号码：该人员的电话号码

输出要求：
1. 严格按以下格式输出，每个字段单独一行：
姓名：内容
工作单位：内容
科室：内容
职称：内容
职务类别：内容
身份证：内容
银行卡号：内容
银行类型：内容
电话号码：内容
2. 多张图片信息不一致时，在内容后标注来源
3. 无对应信息的字段填"无"
4. 只输出上述内容，不要其他多余文字
```
