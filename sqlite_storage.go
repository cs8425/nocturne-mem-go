package nocturnemem

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	_ "github.com/ncruces/go-sqlite3/driver"
)

type sqliteStorage struct {
	db *sql.DB
}

type sqliteTx struct {
	tx *sql.Tx
}

func NewSQLiteStorage() Storage {
	return &sqliteStorage{}
}

func (s *sqliteStorage) Open(path string) error {
	if s.db != nil {
		s.db.Close()
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return err
	}

	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return err
	}
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		db.Close()
		return err
	}

	db.SetMaxOpenConns(1)
	s.db = db

	return s.migrate()
}

func (s *sqliteStorage) Close() error {
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

func (s *sqliteStorage) BeginTx(readOnly bool) (Tx, error) {
	if s.db == nil {
		return nil, errors.New("database not open")
	}
	tx, err := s.db.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: readOnly})
	if err != nil {
		return nil, err
	}
	return &sqliteTx{tx: tx}, nil
}

func (t *sqliteTx) Commit() error {
	return t.tx.Commit()
}

func (t *sqliteTx) Rollback() error {
	return t.tx.Rollback()
}

func (s *sqliteStorage) migrate() error {
	schema := []string{
		`CREATE TABLE IF NOT EXISTS nodes (
			uuid TEXT PRIMARY KEY,
			content TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL,
			last_accessed_at INTEGER NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS edges (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			parent_uuid TEXT,
			child_uuid TEXT NOT NULL,
			name TEXT NOT NULL,
			priority INTEGER NOT NULL,
			disclosure TEXT NOT NULL,
			FOREIGN KEY(parent_uuid) REFERENCES nodes(uuid) ON DELETE CASCADE,
			FOREIGN KEY(child_uuid) REFERENCES nodes(uuid) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS paths (
			domain TEXT NOT NULL,
			path TEXT NOT NULL,
			edge_id INTEGER,
			node_uuid TEXT NOT NULL,
			PRIMARY KEY(domain, path),
			FOREIGN KEY(edge_id) REFERENCES edges(id) ON DELETE CASCADE,
			FOREIGN KEY(node_uuid) REFERENCES nodes(uuid) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS memory_records (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			node_uuid TEXT NOT NULL,
			content TEXT NOT NULL,
			deprecated INTEGER NOT NULL,
			created_at INTEGER NOT NULL,
			FOREIGN KEY(node_uuid) REFERENCES nodes(uuid) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS glossary (
			keyword TEXT NOT NULL,
			node_uuid TEXT NOT NULL,
			PRIMARY KEY(keyword, node_uuid),
			FOREIGN KEY(node_uuid) REFERENCES nodes(uuid) ON DELETE CASCADE
		);`,
	}

	for _, stmt := range schema {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}

	// Initialize root node and boot URIs
	return s.initializeData()
}

// initializeData creates the root node and boot URIs if database is empty.
func (s *sqliteStorage) initializeData() error {
	// Check if root node exists
	row := s.db.QueryRow("SELECT uuid FROM nodes WHERE uuid = ?", RootNodeUUID)
	var existingUUID string
	err := row.Scan(&existingUUID)

	if err == nil {
		// Root node already exists, data is initialized
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}

	// Create root node
	now := time.Now().Unix()
	if _, err := s.db.Exec(
		"INSERT INTO nodes (uuid, content, created_at, updated_at, last_accessed_at) VALUES (?, ?, ?, ?, ?)",
		RootNodeUUID,
		"",
		now,
		now,
		now,
	); err != nil {
		return err
	}

	return nil
}

func (s *sqliteStorage) GetPath(domain, path string) (*PathRecord, error) {
	row := s.db.QueryRow("SELECT domain, path, edge_id, node_uuid FROM paths WHERE domain = ? AND path = ?", domain, path)
	var record PathRecord
	if err := scanPathRecord(row, &record); err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *sqliteStorage) GetNode(uuid string) (*Node, error) {
	row := s.db.QueryRow("SELECT uuid, content, created_at, updated_at, last_accessed_at FROM nodes WHERE uuid = ?", uuid)
	var node Node
	if err := row.Scan(&node.UUID, &node.Content, &node.CreatedAt, &node.UpdatedAt, &node.LastAccessedAt); err != nil {
		return nil, err
	}
	return &node, nil
}

func (s *sqliteStorage) GetEdge(id int64) (*Edge, error) {
	row := s.db.QueryRow("SELECT id, parent_uuid, child_uuid, name, priority, disclosure FROM edges WHERE id = ?", id)
	var edge Edge
	var parentUUID sql.NullString
	if err := row.Scan(&edge.ID, &parentUUID, &edge.ChildUUID, &edge.Name, &edge.Priority, &edge.Disclosure); err != nil {
		return nil, err
	}
	if parentUUID.Valid {
		edge.ParentUUID = parentUUID.String
	}
	return &edge, nil
}

func (s *sqliteStorage) CreateNode(node *Node) error {
	_, err := s.db.Exec(
		"INSERT INTO nodes (uuid, content, created_at, updated_at, last_accessed_at) VALUES (?, ?, ?, ?, ?)",
		node.UUID,
		node.Content,
		node.CreatedAt,
		node.UpdatedAt,
		node.LastAccessedAt,
	)
	return err
}

func (s *sqliteStorage) UpdateNode(node *Node) error {
	_, err := s.db.Exec(
		"UPDATE nodes SET content = ?, updated_at = ?, last_accessed_at = ? WHERE uuid = ?",
		node.Content,
		node.UpdatedAt,
		node.LastAccessedAt,
		node.UUID,
	)
	return err
}

func (s *sqliteStorage) CreateEdge(edge *Edge) error {
	res, err := s.db.Exec(
		"INSERT INTO edges (parent_uuid, child_uuid, name, priority, disclosure) VALUES (?, ?, ?, ?, ?)",
		nullIfEmpty(edge.ParentUUID),
		edge.ChildUUID,
		edge.Name,
		edge.Priority,
		edge.Disclosure,
	)
	if err != nil {
		return err
	}
	edgeID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	edge.ID = edgeID
	return nil
}

func (s *sqliteStorage) UpdateEdge(edge *Edge) error {
	_, err := s.db.Exec(
		"UPDATE edges SET parent_uuid = ?, child_uuid = ?, name = ?, priority = ?, disclosure = ? WHERE id = ?",
		nullIfEmpty(edge.ParentUUID),
		edge.ChildUUID,
		edge.Name,
		edge.Priority,
		edge.Disclosure,
		edge.ID,
	)
	return err
}

func (s *sqliteStorage) DeleteEdge(id int64) error {
	_, err := s.db.Exec("DELETE FROM edges WHERE id = ?", id)
	return err
}

func (s *sqliteStorage) CreatePath(path *PathRecord) error {
	_, err := s.db.Exec(
		"INSERT INTO paths (domain, path, edge_id, node_uuid) VALUES (?, ?, ?, ?)",
		path.Domain,
		path.Path,
		nullIfZero(path.EdgeID),
		path.NodeUUID,
	)
	return err
}

func nullIfZero(value int64) interface{} {
	if value == 0 {
		return nil
	}
	return value
}

func (s *sqliteStorage) UpdateMemoryRecord(memory *MemoryRecord) error {
	if memory.ID > 0 {
		_, err := s.db.Exec(
			"UPDATE memory_records SET content = ?, deprecated = ?, created_at = ? WHERE id = ?",
			memory.Content,
			boolToInt(memory.Deprecated),
			memory.CreatedAt,
			memory.ID,
		)
		return err
	}
	res, err := s.db.Exec(
		"INSERT INTO memory_records (node_uuid, content, deprecated, created_at) VALUES (?, ?, ?, ?)",
		memory.NodeUUID,
		memory.Content,
		boolToInt(memory.Deprecated),
		memory.CreatedAt,
	)
	if err != nil {
		return err
	}
	memoryID, err := res.LastInsertId()
	if err != nil {
		return err
	}
	memory.ID = memoryID
	return nil
}

func (s *sqliteStorage) DeletePath(domain, path string) error {
	_, err := s.db.Exec("DELETE FROM paths WHERE domain = ? AND path = ?", domain, path)
	return err
}

func (s *sqliteStorage) DeleteNode(uuid string) error {
	_, err := s.db.Exec("DELETE FROM nodes WHERE uuid = ?", uuid)
	return err
}

func (s *sqliteStorage) ListChildren(nodeUUID string) ([]*PathRecord, error) {
	rows, err := s.db.Query(
		`SELECT p.domain, p.path, p.edge_id, p.node_uuid
		FROM paths p
		INNER JOIN edges e ON p.edge_id = e.id
		WHERE e.parent_uuid = ?
		ORDER BY p.path ASC`,
		nodeUUID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*PathRecord
	for rows.Next() {
		var record PathRecord
		if err := scanPathRecord(rows, &record); err != nil {
			return nil, err
		}
		result = append(result, &record)
	}
	return result, rows.Err()
}

func (s *sqliteStorage) ListPathsForNode(nodeUUID string) ([]*PathRecord, error) {
	rows, err := s.db.Query(
		"SELECT domain, path, edge_id, node_uuid FROM paths WHERE node_uuid = ? ORDER BY domain, path ASC",
		nodeUUID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*PathRecord
	for rows.Next() {
		var record PathRecord
		if err := scanPathRecord(rows, &record); err != nil {
			return nil, err
		}
		result = append(result, &record)
	}
	return result, rows.Err()
}

func (s *sqliteStorage) UpdateGlossary(keyword string, nodeUUID string, add bool) error {
	if add {
		_, err := s.db.Exec("INSERT OR IGNORE INTO glossary (keyword, node_uuid) VALUES (?, ?)", keyword, nodeUUID)
		return err
	}
	_, err := s.db.Exec("DELETE FROM glossary WHERE keyword = ? AND node_uuid = ?", keyword, nodeUUID)
	return err
}

func (s *sqliteStorage) ListGlossary(nodeUUID string) ([]string, error) {
	rows, err := s.db.Query("SELECT keyword FROM glossary WHERE node_uuid = ? ORDER BY keyword ASC", nodeUUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var keywords []string
	for rows.Next() {
		var keyword string
		if err := rows.Scan(&keyword); err != nil {
			return nil, err
		}
		keywords = append(keywords, keyword)
	}
	return keywords, rows.Err()
}

func (s *sqliteStorage) Search(query, domain string, limit int) ([]*SearchResult, error) {
	var args []any
	where := "WHERE 1 = 1"
	if domain != "" {
		where += " AND p.domain = ?"
		args = append(args, domain)
	}
	searchQuery := "%" + strings.ReplaceAll(query, "%", "\\%") + "%"
	where += " AND (n.content LIKE ? OR p.path LIKE ?)"
	args = append(args, searchQuery, searchQuery)
	if limit <= 0 {
		limit = 50
	}
	args = append(args, limit)

	rows, err := s.db.Query(
		`SELECT p.domain, p.path, e.priority, e.disclosure, n.content
		FROM paths p
		LEFT JOIN edges e ON p.edge_id = e.id
		LEFT JOIN nodes n ON p.node_uuid = n.uuid
		`+where+`
		ORDER BY e.priority DESC, p.path ASC
		LIMIT ?`,
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []*SearchResult
	for rows.Next() {
		var domainText string
		var pathText string
		var content string
		var priority sql.NullInt64
		var disclosure sql.NullString
		var result SearchResult
		if err := rows.Scan(&domainText, &pathText, &priority, &disclosure, &content); err != nil {
			return nil, err
		}
		if priority.Valid {
			result.Priority = int(priority.Int64)
		}
		if disclosure.Valid {
			result.Disclosure = disclosure.String
		}
		result.URI = buildURI(domainText, pathText)
		result.Snippet = summarizeContent(content)
		results = append(results, &result)
	}
	return results, rows.Err()
}

func nullIfEmpty(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func summarizeContent(text string) string {
	if len(text) <= 120 {
		return text
	}
	return text[:120]
}

func scanPathRecord(scanner interface {
	Scan(dest ...interface{}) error
}, record *PathRecord) error {
	var edgeID sql.NullInt64
	if err := scanner.Scan(&record.Domain, &record.Path, &edgeID, &record.NodeUUID); err != nil {
		return err
	}
	if edgeID.Valid {
		record.EdgeID = edgeID.Int64
	} else {
		record.EdgeID = 0
	}
	return nil
}
