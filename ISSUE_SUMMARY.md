# 前端问题总结

## 问题描述

点击"任务日志"菜单时出现错误:
```
Error fetching tasks: TypeError: Cannot read properties of undefined (reading 'main')
```

## 根本原因

Wails 在 Linux 上由于 GTK/WebKit 信号处理问题在启动时崩溃,导致:
1. **GTK 窗口创建失败** - WebKit 在初始化时 SIGABRT
2. **后端服务器未启动** - 崩溃发生在服务器监听之前
3. **前端绑定不可用** - `window.go` 和 `window.runtime` 对象未注入

## 已实施的修复

### 1. 添加了 Wails 可用性检测
- 创建了 `src/lib/wails.ts` 工具函数
- 检测 `window.go` 和 `window.runtime` 是否存在
- 提供友好的错误消息

### 2. 更新了 Hooks
- `useTasks.ts` - 添加了 Wails 检测
- 在调用后端方法前检查运行时

### 3. 添加了警告横幅
- `WailsWarningBanner.tsx` - 显示访问提示
- 集成到 Layout 组件中

## 当前状态

### 工作的部分:
- ✅ Go 后端代码编译成功
- ✅ 数据库初始化正常
- ✅ 前端代码无编译错误
- ✅ Vite 开发服务器运行 (localhost:5173)

### 不工作的部分:
- ❌ Wails GTK 窗口 (Linux 已知问题)
- ❌ Wails 开发服务器 (localhost:34115) - 崩溃前未启动
- ❌ 前端无法调用后端 API

## 解决方案选项

### 选项 1: 使用 Windows 进行开发 (推荐)
Wails 在 Windows 上稳定性更好,不会遇到 GTK 问题。

### 选项 2: 使用 Headless 模式
修改 Wails 配置为无 GUI 模式,仅运行 API 服务器:

```bash
# 需要修改 main.go,创建仅 HTTP 服务器版本
```

### 选项 3: 分离前后端开发
1. 后端:创建独立的 HTTP API 服务器
2. 前端:通过标准 HTTP 调用而不是 Wails 绑定

### 选项 4: 使用容器化开发环境
在 Docker 中运行完整的桌面环境。

## 推荐的下一步

### 立即可行(临时方案):

创建一个独立的 HTTP API 服务器用于开发:

```go
// dev_server.go
package main

import (
    "log"
    "net/http"
    "qiwei-doctor-bot/internal/database"
    
    "github.com/labstack/echo/v4"
    "github.com/labstack/echo/v4/middleware"
)

func main() {
    // Initialize database
    if err := database.Initialize(); err != nil {
        log.Fatal(err)
    }
    defer database.Close()
    
    e := echo.New()
    e.Use(middleware.CORS())
    
    app := NewApp()
    
    // Register API routes
    e.GET("/api/tasks", func(c echo.Context) error {
        status := c.QueryParam("status")
        tasks, err := app.GetTasks(status)
        if err != nil {
            return c.JSON(500, map[string]string{"error": err.Error()})
        }
        return c.JSON(200, tasks)
    })
    
    // ... more routes
    
    log.Println("Dev server starting on :8080")
    e.Start(":8080")
}
```

然后修改前端调用 `http://localhost:8080/api/*` 而不是 Wails 绑定。

### 长期方案:

1. **优先考虑 Windows 开发** - 这是 Wails 团队推荐的主要开发平台
2. **等待 Wails v3** - 计划改进 Linux 支持
3. **考虑 Tauri** - 另一个跨平台框架,在 Linux 上可能更稳定

## 相关链接

- [Wails Linux Issues](https://github.com/wailsapp/wails/issues?q=is%3Aissue+linux+gtk)
- [Signal Handling Problem](https://github.com/wailsapp/wails/issues/2976)
- 内部文档: `LINUX_SETUP.md`, `STARTUP_STATUS.md`
