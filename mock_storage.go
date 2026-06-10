package nocturnemem

import (
	"errors"
	"strings"
	"sync"
)

// Simple in-memory Storage implementation for unit tests.
type mockStorage struct {
	mu            sync.Mutex
	nodes         map[string]*Node
	edges         map[int64]*Edge
	paths         map[string]*PathRecord // key: domain|path
	memRecords    map[int64]*MemoryRecord
	glossary      map[string]map[string]bool // keyword -> nodeUUID -> true
	edgeCounter   int64
	memoryCounter int64
}

type mockTx struct{}

func NewMockStorage() Storage {
	return &mockStorage{
		nodes:      make(map[string]*Node),
		edges:      make(map[int64]*Edge),
		paths:      make(map[string]*PathRecord),
		memRecords: make(map[int64]*MemoryRecord),
		glossary:   make(map[string]map[string]bool),
	}
}

func (m *mockStorage) Open(path string) error            { return nil }
func (m *mockStorage) Close() error                      { return nil }
func (m *mockStorage) BeginTx(readOnly bool) (Tx, error) { return &mockTx{}, nil }
func (t *mockTx) Commit() error                          { return nil }
func (t *mockTx) Rollback() error                        { return nil }

func makeKey(domain, path string) string { return domain + "|" + path }

func (m *mockStorage) GetPath(domain, path string) (*PathRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec, ok := m.paths[makeKey(domain, path)]
	if !ok {
		return nil, errors.New("sql: no rows in result set")
	}
	// return copy
	c := *rec
	return &c, nil
}

func (m *mockStorage) GetNode(uuid string) (*Node, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, ok := m.nodes[uuid]
	if !ok {
		return nil, errors.New("sql: no rows in result set")
	}
	c := *n
	return &c, nil
}

func (m *mockStorage) GetEdge(id int64) (*Edge, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.edges[id]
	if !ok {
		return nil, errors.New("sql: no rows in result set")
	}
	c := *e
	return &c, nil
}

func (m *mockStorage) CreateNode(node *Node) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if node.UUID == "" {
		node.UUID = newUUID()
	}
	m.nodes[node.UUID] = &Node{
		UUID:           node.UUID,
		Content:        node.Content,
		CreatedAt:      node.CreatedAt,
		UpdatedAt:      node.UpdatedAt,
		LastAccessedAt: node.LastAccessedAt,
	}
	return nil
}

func (m *mockStorage) UpdateNode(node *Node) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.nodes[node.UUID]; !ok {
		return errors.New("node not found")
	}
	m.nodes[node.UUID] = &Node{UUID: node.UUID, Content: node.Content, CreatedAt: node.CreatedAt, UpdatedAt: node.UpdatedAt, LastAccessedAt: node.LastAccessedAt}
	return nil
}

func (m *mockStorage) CreateEdge(edge *Edge) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.edgeCounter++
	edge.ID = m.edgeCounter
	m.edges[edge.ID] = &Edge{ID: edge.ID, ParentUUID: edge.ParentUUID, ChildUUID: edge.ChildUUID, Name: edge.Name, Priority: edge.Priority, Disclosure: edge.Disclosure}
	return nil
}

func (m *mockStorage) UpdateEdge(edge *Edge) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.edges[edge.ID]; !ok {
		return errors.New("edge not found")
	}
	m.edges[edge.ID] = &Edge{ID: edge.ID, ParentUUID: edge.ParentUUID, ChildUUID: edge.ChildUUID, Name: edge.Name, Priority: edge.Priority, Disclosure: edge.Disclosure}
	return nil
}

func (m *mockStorage) DeleteEdge(id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.edges, id)
	// remove paths referencing edge
	for k, p := range m.paths {
		if p.EdgeID == id {
			p.EdgeID = 0
			m.paths[k] = p
		}
	}
	return nil
}

func (m *mockStorage) CreatePath(path *PathRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := makeKey(path.Domain, path.Path)
	m.paths[k] = &PathRecord{Domain: path.Domain, Path: path.Path, EdgeID: path.EdgeID, NodeUUID: path.NodeUUID}
	return nil
}

func (m *mockStorage) UpdateMemoryRecord(memory *MemoryRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if memory.ID > 0 {
		m.memRecords[memory.ID] = &MemoryRecord{ID: memory.ID, NodeUUID: memory.NodeUUID, Content: memory.Content, Deprecated: memory.Deprecated, CreatedAt: memory.CreatedAt}
		return nil
	}
	m.memoryCounter++
	memory.ID = m.memoryCounter
	m.memRecords[memory.ID] = &MemoryRecord{ID: memory.ID, NodeUUID: memory.NodeUUID, Content: memory.Content, Deprecated: memory.Deprecated, CreatedAt: memory.CreatedAt}
	return nil
}

func (m *mockStorage) DeletePath(domain, path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.paths, makeKey(domain, path))
	return nil
}

func (m *mockStorage) DeleteNode(uuid string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.nodes, uuid)
	// remove paths
	for k, p := range m.paths {
		if p.NodeUUID == uuid {
			delete(m.paths, k)
		}
	}
	return nil
}

func (m *mockStorage) ListChildren(nodeUUID string) ([]*PathRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var res []*PathRecord
	for _, p := range m.paths {
		if p.EdgeID == 0 {
			continue
		}
		e, ok := m.edges[p.EdgeID]
		if !ok {
			continue
		}
		if ed := e.ParentUUID; ed == nodeUUID {
			c := *p
			res = append(res, &c)
		}
	}
	return res, nil
}

func (m *mockStorage) ListPathsForNode(nodeUUID string) ([]*PathRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var res []*PathRecord
	for _, p := range m.paths {
		if p.NodeUUID == nodeUUID {
			c := *p
			res = append(res, &c)
		}
	}
	return res, nil
}

func (m *mockStorage) UpdateGlossary(keyword string, nodeUUID string, add bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if add {
		if _, ok := m.glossary[keyword]; !ok {
			m.glossary[keyword] = make(map[string]bool)
		}
		m.glossary[keyword][nodeUUID] = true
		return nil
	}
	if kw, ok := m.glossary[keyword]; ok {
		delete(kw, nodeUUID)
	}
	return nil
}

func (m *mockStorage) ListGlossary(nodeUUID string) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for kw, nodes := range m.glossary {
		if nodes[nodeUUID] {
			out = append(out, kw)
		}
	}
	return out, nil
}

func (m *mockStorage) Search(query, domain string, limit int) ([]*SearchResult, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*SearchResult
	q := strings.ToLower(query)
	for _, p := range m.paths {
		if domain != "" && p.Domain != domain {
			continue
		}
		n, ok := m.nodes[p.NodeUUID]
		if !ok {
			continue
		}
		if strings.Contains(strings.ToLower(n.Content), q) || strings.Contains(strings.ToLower(p.Path), q) {
			pr := 0
			dis := ""
			if edge, ok := m.edges[p.EdgeID]; ok {
				pr = edge.Priority
				dis = edge.Disclosure
			}
			out = append(out, &SearchResult{URI: buildURI(p.Domain, p.Path), Snippet: summarizeContent(n.Content), Priority: pr, Disclosure: dis})
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}
