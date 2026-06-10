package nocturnemem

import (
	"strconv"
	"testing"
	"time"
)

func TestCreateReadUpdateDelete_WithMock(t *testing.T) {
	storage := NewMockStorage()
	svc := NewMemoryService(storage)

	// Create root
	uri, err := svc.CreateMemory("", "content A", 0, "public", "root")
	if err != nil {
		t.Fatalf("CreateMemory failed: %v", err)
	}

	view, err := svc.ReadMemory(uri)
	if err != nil {
		t.Fatalf("ReadMemory failed: %v", err)
	}
	if view.Content != "content A" {
		t.Fatalf("unexpected content: %s", view.Content)
	}

	// Update (replace)
	if err := svc.UpdateMemory(uri, "A", "B", "", nil, nil); err != nil {
		t.Fatalf("UpdateMemory replace failed: %v", err)
	}
	view, _ = svc.ReadMemory(uri)
	if view.Content != "content B" {
		t.Fatalf("unexpected content after replace: %s", view.Content)
	}

	// Append
	if err := svc.UpdateMemory(uri, "", "", " ++", nil, nil); err != nil {
		t.Fatalf("UpdateMemory append failed: %v", err)
	}
	view, _ = svc.ReadMemory(uri)
	if view.Content != "content B ++" {
		t.Fatalf("unexpected content after append: %s", view.Content)
	}

	// Alias
	alias := "default://root/alias"
	if err := svc.AddAlias(alias, uri, 7, "alias"); err != nil {
		t.Fatalf("AddAlias failed: %v", err)
	}
	av, err := svc.ReadMemory(alias)
	if err != nil {
		t.Fatalf("ReadMemory(alias) failed: %v", err)
	}
	if av.Content != view.Content {
		t.Fatalf("alias content mismatch")
	}
	if av.Priority != 7 {
		t.Fatalf("alias priority mismatch %d", av.Priority)
	}

	// Triggers
	k, err := svc.ManageTriggers(uri, []string{"todo", "note"}, nil)
	if err != nil {
		t.Fatalf("ManageTriggers add failed: %v", err)
	}
	if len(k) != 2 {
		t.Fatalf("expected 2 keywords, got %d", len(k))
	}

	// Search
	res, err := svc.SearchMemory("content", "", 10)
	if err != nil {
		t.Fatalf("SearchMemory failed: %v", err)
	}
	if len(res) == 0 {
		t.Fatalf("expected search results")
	}

	// Delete alias then root
	if err := svc.DeleteMemory(alias); err != nil {
		t.Fatalf("DeleteMemory(alias) failed: %v", err)
	}
	if err := svc.DeleteMemory(uri); err != nil {
		t.Fatalf("DeleteMemory(root) failed: %v", err)
	}

	// deleted
	if _, err := svc.ReadMemory(uri); err == nil {
		t.Fatalf("expected read to fail after delete")
	}
}

func TestEdgeCases_WithMock(t *testing.T) {
	storage := NewMockStorage()
	svc := NewMemoryService(storage)

	// Missing parent
	if _, err := svc.CreateMemory("default://no/such", "x", 0, "", "child"); err == nil {
		t.Fatalf("expected error when parent missing")
	}

	// Duplicate path
	if _, err := svc.CreateMemory("", "a", 0, "", "dup"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateMemory("", "b", 0, "", "dup"); err == nil {
		t.Fatalf("expected duplicate path error")
	}

	// Update non-existing
	if err := svc.UpdateMemory("default://nope", "", "", "", nil, nil); err == nil {
		t.Fatalf("expected update error for missing")
	}

	// Add alias where parent missing
	if err := svc.AddAlias("default://nope/alias", "default://dup", 0, ""); err == nil {
		t.Fatalf("expected alias parent missing error")
	}

	// many operations quickly
	uri, _ := svc.CreateMemory("", "fast", 0, "", "f1")
	for i := 0; i < 10; i++ {
		_ = svc.AddAlias("default://f1/alias"+strconv.Itoa(i), uri, i, "")
	}
	// search limit
	res, _ := svc.SearchMemory("fast", "", 5)
	if len(res) > 5 {
		t.Fatalf("expected limit honored")
	}

	// glossary remove
	_, _ = svc.ManageTriggers(uri, []string{"a", "b"}, nil)
	k, _ := svc.ManageTriggers(uri, nil, []string{"a"})
	if len(k) != 1 {
		t.Fatalf("expected 1 keyword after remove")
	}

	_ = time.Now()
}
