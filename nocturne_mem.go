package nocturnemem

// MemoryService 定義 Nocturne Memory 的核心操作介面。
// 所有方法都是 LLM agent 友善的設計，易於轉換為 tool call schemas。
type MemoryService interface {
	// CreateMemory 在給定的父路徑下建立新記憶。
	// 若 parentURI 為空，則建立根層級記憶。
	// title 用來生成路徑片段，必須非空且唯一（相對於父路徑）。
	// 返回新記憶的完整 URI（格式：domain://path）與錯誤。
	CreateMemory(parentURI, content string, priority int, disclosure, title string) (string, error)

	// ReadMemory 根據 URI 讀取記憶詳情。
	// 返回 MemoryView 包含內容、優先級、揭露層級、別名列表與子記憶列表。
	ReadMemory(uri string) (*MemoryView, error)

	// UpdateMemory 更新記憶內容或邊界屬性（優先級、揭露）。
	// oldString & newString：做字串替換（若都非空）。
	// appendText：追加文本到內容末尾。
	// priority & disclosure：指標指向新值，若為 nil 則不修改（僅對非根路徑有效）。
	UpdateMemory(uri, oldString, newString, appendText string, priority *int, disclosure *string) error

	// DeleteMemory 刪除指定 URI 的記憶。
	// 若該記憶還有其他別名，僅刪除該路徑；否則刪除整個記憶節點。
	DeleteMemory(uri string) error

	// AddAlias 為現有記憶建立別名（另一條路徑指向同一記憶）。
	// newURI：新別名的路徑。
	// targetURI：目標記憶的 URI。
	// 別名可設定自己的優先級與揭露層級。
	AddAlias(newURI, targetURI string, priority int, disclosure string) error

	// ManageTriggers 管理記憶的關鍵詞觸發標籤。
	// add：要新增的關鍵詞列表。
	// remove：要移除的關鍵詞列表。
	// 返回目前該記憶的全部關鍵詞列表。
	ManageTriggers(uri string, add, remove []string) ([]string, error)

	// SearchMemory 全文搜尋記憶。
	// query：搜尋字串。
	// domain：限制搜尋域名（空字串表示全域搜尋）。
	// limit：返回結果上限。
	// 返回符合條件的 SearchResult 列表。
	SearchMemory(query, domain string, limit int) ([]*SearchResult, error)
}

type Storage interface {
	Open(path string) error
	Close() error
	BeginTx(readOnly bool) (Tx, error)

	GetPath(domain, path string) (*PathRecord, error)
	GetNode(uuid string) (*Node, error)
	GetEdge(id int64) (*Edge, error)
	CreateNode(node *Node) error
	UpdateNode(node *Node) error
	CreateEdge(edge *Edge) error
	UpdateEdge(edge *Edge) error
	DeleteEdge(id int64) error
	CreatePath(path *PathRecord) error
	UpdateMemoryRecord(memory *MemoryRecord) error
	DeletePath(domain, path string) error
	DeleteNode(uuid string) error
	ListChildren(nodeUUID string) ([]*PathRecord, error)
	ListPathsForNode(nodeUUID string) ([]*PathRecord, error)
	UpdateGlossary(keyword string, nodeUUID string, add bool) error
	ListGlossary(nodeUUID string) ([]string, error)
	Search(query, domain string, limit int) ([]*SearchResult, error)
}

type Tx interface {
	Commit() error
	Rollback() error
}

type Node struct {
	UUID           string
	CreatedAt      int64
	UpdatedAt      int64
	Content        string
	LastAccessedAt int64
}

type Edge struct {
	ID         int64
	ParentUUID string
	ChildUUID  string
	Name       string
	Priority   int
	Disclosure string
}

type PathRecord struct {
	Domain   string
	Path     string
	EdgeID   int64
	NodeUUID string
}

type MemoryRecord struct {
	ID         int64
	NodeUUID   string
	Content    string
	Deprecated bool
	CreatedAt  int64
}

type SearchResult struct {
	URI        string
	Snippet    string
	Priority   int
	Disclosure string
}

type MemoryView struct {
	URI        string
	Content    string
	Priority   int
	Disclosure string
	Aliases    []string
	Children   []string
}
