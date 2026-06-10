# Nocturne Memory Go

Nocturne Memory 的 Go 版本實作，一個為 LLM agents 設計的嵌入式記憶系統。

## 概述

本庫提供 `MemoryService` interface，支持：
- **創建/讀取/更新/刪除記憶**：階層化的記憶樹狀結構
- **別名系統**：同一份記憶可有多條路徑存取
- **優先級與揭露**：控制記憶的存取等級與重要性
- **關鍵詞觸發**：透過 glossary 標籤搜尋相關記憶
- **全文搜尋**：快速查詢記憶內容

## 設計目標

- **LLM 友善**：每個 API 明確定義輸入輸出，可直接轉換為 tool call schemas
- **後端無關**：透過 `Storage` interface 支援不同 backend（SQLite、BboltDB 等）
- **可嵌入**：作為 Go library 直接導入，無需外部服務
- **可測試**：提供 in-memory mock storage，方便單元測試

## 配置

### 域名（Domains）

記憶按域名組織。有效的域名定義在 `config.go` 中：
- `core`: 核心身份與代理記憶（預設）
- `writer`: 寫手相關記憶
- `game`: 遊戲相關記憶
- `notes`: 一般筆記
- `narrative`: 故事與敘事背景

URI 格式為 `域名://路徑`，例如 `core://agent` 或 `writer://characters`。

### 啟動 URIs（Boot URIs）

首次建立資料庫時，系統會初始化預設的記憶樹：
- `core://agent` - AI 的身份與記憶
- `core://my_user` - 用戶相關記憶
- `core://agent/my_user` - 代理與用戶的關係

可在 `config.go` 修改 `BootURIs` map 來自訂。

## 使用方式

### 初始化

```go
// 使用 SQLite 後端
storage := NewSQLiteStorage()
if err := storage.Open("memory.db"); err != nil {
    log.Fatal(err)
}
defer storage.Close()

// 建立服務
svc := NewMemoryService(storage)

// 首次運行時初始化預設記憶樹
if err := InitBootURIs(svc); err != nil {
    log.Printf("提示：啟動 URIs 已存在或初始化失敗: %v", err)
    // 不是致命錯誤；啟動 URIs 可能已初始化
}
```

### 基本操作

```go
// 建立根記憶（使用預設 'core' 域名）
uri, _ := svc.CreateMemory("", "我的核心設定", 10, "public", "config")
// 結果："core://config"（自動使用預設域名前綴）

// 建立子記憶
child, _ := svc.CreateMemory(uri, "具體設定項目", 5, "internal", "item1")
// 結果："core://config/item1"

// 讀取記憶
view, _ := svc.ReadMemory(child)
fmt.Println(view.Content)  // "具體設定項目"
fmt.Println(view.Priority) // 5

// 更新記憶內容
svc.UpdateMemory(child, "設定項目", "新的設定項目", "", nil, nil)

// 新增別名（多個路徑指向同一記憶）
svc.AddAlias("core://settings/config-alias", uri, 8, "shortcut")

// 管理觸發詞
keywords, _ := svc.ManageTriggers(uri, []string{"重要", "待辦"}, nil)

// 在特定域名中搜尋
results, _ := svc.SearchMemory("設定", "core", 10)

// 刪除
svc.DeleteMemory(child)
```

## 架構

- `config.go`：配置（域名、啟動 URIs、常數）
- `nocturne_mem.go`：MemoryService interface 與資料型別定義
- `service.go`：MemoryService 實作，包含業務邏輯
- `init.go`：初始化輔助函數（InitBootURIs）
- `sqlite_storage.go`：SQLite 後端實作
- `mock_storage.go`：in-memory mock，用於測試
- `api_unit_tests.go` / `mock_storage_test.go`：單元測試
- `integration_test.go`：SQLite 整合測試

## LLM Tool 定義

見 `llm_tools_schema.md` 了解如何將 MemoryService API 定義為 LLM tool calls。

## 感謝

本 Go 版本實作基於原始專案 [Nocturne Memory](https://github.com/Dataojitori/nocturne_memory)，該專案為 LLM agents 提供了全面的階層化記憶系統。原始專案展示了一種創新的記憶組織方法，包括版本控制、揭露層級檢索和語義分組。

我們感謝原始專案的設計和架構，這些對本次 Go 版本的重寫有很大的啟發。