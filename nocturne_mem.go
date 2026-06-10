package nocturnemem

// NOTE: Go package names cannot contain hyphens, so the module path is
// "nocturne-mem" while package declarations use the valid identifier
// "nocturnemem".

// MemoryService defines the core operations for Nocturne Memory.
type MemoryService interface {
	CreateMemory(parentURI, content string, priority int, disclosure, title string) (string, error)
	ReadMemory(uri string) (*MemoryView, error)
	UpdateMemory(uri, oldString, newString, appendText string, priority *int, disclosure *string) error
	DeleteMemory(uri string) error
	AddAlias(newURI, targetURI string, priority int, disclosure string) error
	ManageTriggers(uri string, add, remove []string) ([]string, error)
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
