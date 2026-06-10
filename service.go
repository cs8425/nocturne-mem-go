package nocturnemem

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

type sqliteService struct {
	storage Storage
}

func NewMemoryService(storage Storage) MemoryService {
	return &sqliteService{storage: storage}
}

const defaultDomain = "default"

func parseURI(uri string) (string, string) {
	if idx := strings.Index(uri, "://"); idx >= 0 {
		domain := uri[:idx]
		path := strings.Trim(uri[idx+3:], "/")
		return domain, path
	}
	return defaultDomain, strings.Trim(uri, "/")
}

func joinPath(parent, child string) string {
	parent = strings.Trim(parent, "/")
	child = strings.Trim(child, "/")
	if parent == "" {
		return child
	}
	return parent + "/" + child
}

func pathDir(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[:i]
	}
	return ""
}

func pathBase(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

func (s *sqliteService) CreateMemory(parentURI, content string, priority int, disclosure, title string) (string, error) {
	title = strings.Trim(title, "/")
	if title == "" {
		return "", errors.New("title is required")
	}

	domain, parentPath := parseURI(parentURI)
	if parentURI != "" {
		parentDomain, parentPathParsed := parseURI(parentURI)
		if parentDomain != domain {
			return "", errors.New("parent URI domain mismatch")
		}
		parentPath = parentPathParsed
	}

	newPath := title
	var parentNodeUUID string
	if parentURI != "" {
		parentRecord, err := s.storage.GetPath(domain, parentPath)
		if err != nil {
			return "", fmt.Errorf("parent path not found: %w", err)
		}
		parentNodeUUID = parentRecord.NodeUUID
		newPath = joinPath(parentPath, title)
	}

	if _, err := s.storage.GetPath(domain, newPath); err == nil {
		return "", fmt.Errorf("path already exists: %s", newPath)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}

	node := &Node{
		UUID:           newUUID(),
		CreatedAt:      time.Now().Unix(),
		UpdatedAt:      time.Now().Unix(),
		LastAccessedAt: time.Now().Unix(),
		Content:        content,
	}
	if err := s.storage.CreateNode(node); err != nil {
		return "", err
	}

	if err := s.storage.UpdateMemoryRecord(&MemoryRecord{
		NodeUUID:   node.UUID,
		Content:    content,
		Deprecated: false,
		CreatedAt:  time.Now().Unix(),
	}); err != nil {
		return "", err
	}

	edgeID := int64(0)
	if parentNodeUUID != "" {
		edge := &Edge{
			ParentUUID: parentNodeUUID,
			ChildUUID:  node.UUID,
			Name:       pathBase(newPath),
			Priority:   priority,
			Disclosure: disclosure,
		}
		if err := s.storage.CreateEdge(edge); err != nil {
			return "", err
		}
		edgeID = edge.ID
	}

	if err := s.storage.CreatePath(&PathRecord{
		Domain:   domain,
		Path:     newPath,
		EdgeID:   edgeID,
		NodeUUID: node.UUID,
	}); err != nil {
		return "", err
	}

	return buildURI(domain, newPath), nil
}

func (s *sqliteService) ReadMemory(uri string) (*MemoryView, error) {
	domain, path := parseURI(uri)
	pathRecord, err := s.storage.GetPath(domain, path)
	if err != nil {
		return nil, err
	}

	node, err := s.storage.GetNode(pathRecord.NodeUUID)
	if err != nil {
		return nil, err
	}

	priority := 0
	disclosure := ""
	if pathRecord.EdgeID != 0 {
		edge, err := s.storage.GetEdge(pathRecord.EdgeID)
		if err != nil {
			return nil, err
		}
		priority = edge.Priority
		disclosure = edge.Disclosure
	}

	aliases := []string{}
	paths, err := s.storage.ListPathsForNode(node.UUID)
	if err != nil {
		return nil, err
	}
	for _, record := range paths {
		if record.Domain == domain && record.Path == path {
			continue
		}
		aliases = append(aliases, buildURI(record.Domain, record.Path))
	}

	children := []string{}
	for _, child := range mustListChildren(s.storage, node.UUID) {
		children = append(children, buildURI(child.Domain, child.Path))
	}

	return &MemoryView{
		URI:        buildURI(domain, path),
		Content:    node.Content,
		Priority:   priority,
		Disclosure: disclosure,
		Aliases:    aliases,
		Children:   children,
	}, nil
}

func (s *sqliteService) UpdateMemory(uri, oldString, newString, appendText string, priority *int, disclosure *string) error {
	domain, path := parseURI(uri)
	pathRecord, err := s.storage.GetPath(domain, path)
	if err != nil {
		return err
	}

	node, err := s.storage.GetNode(pathRecord.NodeUUID)
	if err != nil {
		return err
	}

	updated := false
	content := node.Content
	if oldString != "" && newString != "" {
		if !strings.Contains(content, oldString) {
			return errors.New("old string not found in content")
		}
		content = strings.Replace(content, oldString, newString, 1)
		updated = true
	}
	if appendText != "" {
		content += appendText
		updated = true
	}

	if updated {
		node.Content = content
		node.UpdatedAt = time.Now().Unix()
		node.LastAccessedAt = time.Now().Unix()
		if err := s.storage.UpdateNode(node); err != nil {
			return err
		}
		if err := s.storage.UpdateMemoryRecord(&MemoryRecord{
			NodeUUID:   node.UUID,
			Content:    content,
			Deprecated: false,
			CreatedAt:  time.Now().Unix(),
		}); err != nil {
			return err
		}
	}

	if (priority != nil || disclosure != nil) && pathRecord.EdgeID != 0 {
		edge, err := s.storage.GetEdge(pathRecord.EdgeID)
		if err != nil {
			return err
		}
		if priority != nil {
			edge.Priority = *priority
		}
		if disclosure != nil {
			edge.Disclosure = *disclosure
		}
		if err := s.storage.UpdateEdge(edge); err != nil {
			return err
		}
	} else if (priority != nil || disclosure != nil) && pathRecord.EdgeID == 0 {
		return errors.New("cannot update edge metadata for root path")
	}

	return nil
}

func (s *sqliteService) DeleteMemory(uri string) error {
	domain, path := parseURI(uri)
	pathRecord, err := s.storage.GetPath(domain, path)
	if err != nil {
		return err
	}

	nodeUUID := pathRecord.NodeUUID
	edgeID := pathRecord.EdgeID

	if err := s.storage.DeletePath(domain, path); err != nil {
		return err
	}

	paths, err := s.storage.ListPathsForNode(nodeUUID)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		if err := s.storage.DeleteNode(nodeUUID); err != nil {
			return err
		}
	}

	if edgeID != 0 {
		exists := false
		for _, p := range paths {
			if p.EdgeID == edgeID {
				exists = true
				break
			}
		}
		if !exists {
			if err := s.storage.DeleteEdge(edgeID); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *sqliteService) AddAlias(newURI, targetURI string, priority int, disclosure string) error {
	domain, aliasPath := parseURI(newURI)
	targetDomain, targetPath := parseURI(targetURI)
	if targetDomain != domain {
		return errors.New("alias and target must share the same domain")
	}

	targetRecord, err := s.storage.GetPath(targetDomain, targetPath)
	if err != nil {
		return err
	}

	if _, err := s.storage.GetPath(domain, aliasPath); err == nil {
		return fmt.Errorf("alias path already exists: %s", aliasPath)
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	parentPath := pathDir(aliasPath)
	var parentNodeUUID string
	if parentPath != "" {
		parentRecord, err := s.storage.GetPath(domain, parentPath)
		if err != nil {
			return fmt.Errorf("alias parent path not found: %w", err)
		}
		parentNodeUUID = parentRecord.NodeUUID
	}

	edge := &Edge{
		ParentUUID: parentNodeUUID,
		ChildUUID:  targetRecord.NodeUUID,
		Name:       pathBase(aliasPath),
		Priority:   priority,
		Disclosure: disclosure,
	}
	if err := s.storage.CreateEdge(edge); err != nil {
		return err
	}

	return s.storage.CreatePath(&PathRecord{
		Domain:   domain,
		Path:     aliasPath,
		EdgeID:   edge.ID,
		NodeUUID: targetRecord.NodeUUID,
	})
}

func (s *sqliteService) ManageTriggers(uri string, add, remove []string) ([]string, error) {
	domain, path := parseURI(uri)
	pathRecord, err := s.storage.GetPath(domain, path)
	if err != nil {
		return nil, err
	}

	for _, keyword := range add {
		if err := s.storage.UpdateGlossary(keyword, pathRecord.NodeUUID, true); err != nil {
			return nil, err
		}
	}

	for _, keyword := range remove {
		if err := s.storage.UpdateGlossary(keyword, pathRecord.NodeUUID, false); err != nil {
			return nil, err
		}
	}

	return s.storage.ListGlossary(pathRecord.NodeUUID)
}

func (s *sqliteService) SearchMemory(query, domain string, limit int) ([]*SearchResult, error) {
	return s.storage.Search(query, domain, limit)
}

func buildURI(domain, path string) string {
	if domain == "" {
		domain = defaultDomain
	}
	return fmt.Sprintf("%s://%s", domain, strings.Trim(path, "/"))
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func mustListChildren(storage Storage, nodeUUID string) []*PathRecord {
	children, err := storage.ListChildren(nodeUUID)
	if err != nil {
		return nil
	}
	return children
}
