# Nocturne Memory Go Implementation Plan

## 目標

以 SQLite 為首選 backend，在 `nocturne-mem-go` 內建立可嵌入的 Go library。設計上要支持：

- `alias`
- `disclosure`
- `path graph`
- 方便測試與後續替換 backend
- 可被 agent 直接呼叫
- 後續可擴展成 MCP adapter

## 高階架構

1. `domain/model`
   - 定義核心概念：Node / Edge / Path / Memory / SearchResult / MemoryView
2. `storage` interface
   - 定義通用儲存層介面
   - 目前實作 `sqliteStorage`
   - 未來可新增 `bboltStorage` 或其他 backend
3. `service`
   - `MemoryService` 負責業務邏輯
   - 將 graph semantics 放在 service 層而非 backend
4. `adapter`
   - 將 library API 轉成 MCP / REST / CLI 等介面

## 初始實作內容

- 建立 `go.mod`
- 建立核心資料型別與 interface (`nocturne_mem.go`)
- 將 package 設為 `nocturnemem`

## Core API

```go
CreateMemory(parentURI, content string, priority int, disclosure, title string) (string, error)
ReadMemory(uri string) (*MemoryView, error)
UpdateMemory(uri, oldString, newString, appendText string, priority *int, disclosure *string) error
DeleteMemory(uri string) error
AddAlias(newURI, targetURI string, priority int, disclosure string) error
ManageTriggers(uri string, add, remove []string) ([]string, error)
SearchMemory(query, domain string, limit int) ([]*SearchResult, error)
```

## Storage Interface

```go
Open(path string) error
Close() error
BeginTx(readOnly bool) (Tx, error)

GetPath(domain, path string) (*PathRecord, error)
CreateNode(node *Node) error
CreateEdge(edge *Edge) error
CreatePath(path *PathRecord) error
UpdateMemoryRecord(memory *MemoryRecord) error
DeletePath(domain, path string) error
ListChildren(nodeUUID string) ([]*PathRecord, error)
UpdateGlossary(keyword string, nodeUUID string, add bool) error
Search(query, domain string, limit int) ([]*SearchResult, error)
```

## 優先開發步驟

1. 定義 domain model 與 service interface
2. 實作 SQLite schema 與 `sqliteStorage`
3. 實作 `MemoryService` 的核心流程：
   - `CreateMemory`
   - `ReadMemory`
   - `AddAlias`
   - `UpdateMemory`
   - `DeleteMemory`
   - `ManageTriggers`
   - `SearchMemory`
4. 撰寫 unit tests：
   - mock Storage
   - SQLite integration tests
5. 建立簡單 demo 程式
6. 規劃 MCP adapter

## Backend 替換策略

- `MemoryService` 不依賴具體 DB
- 只要實作相同的 `Storage` interface，就能換 backend
- 目前 backend:
  - `sqliteStorage`
  - 未來可加 `bboltStorage`

## SQLite 方案優勢

- 對 `path graph`、`alias`、`disclosure` 查詢更直觀
- debug 方便，可直接使用 SQLite client 檢視資料
- transaction 與約束較成熟
- 未來擴展 search / diagnostic 也較簡單

## 後續優化

- 補上 `namespace` 之前可直接用不同 DB 檔案隔離
- 若需要可再加入版本管理
- 若要更純 Go、無 CGO，可後續實作 `bboltStorage`
