package nocturnemem

import (
	"testing"
)

func TestIntegration_SQLite(t *testing.T) {
	storage := NewSQLiteStorage()
	if err := storage.Open("file::memory:?mode=memory&cache=shared"); err != nil {
		t.Fatalf("Open sqlite failed: %v", err)
	}
	defer storage.Close()

	svc := NewMemoryService(storage)

	root, err := svc.CreateMemory("", "hello sqlite", 0, "public", "root")
	if err != nil {
		t.Fatalf("CreateMemory sqlite failed: %v", err)
	}

	v, err := svc.ReadMemory(root)
	if err != nil {
		t.Fatalf("ReadMemory sqlite failed: %v", err)
	}
	if v.Content != "hello sqlite" {
		t.Fatalf("unexpected content: %s", v.Content)
	}

	// alias
	if err := svc.AddAlias("default://root/alias", root, 3, "a"); err != nil {
		t.Fatalf("AddAlias sqlite failed: %v", err)
	}

	// triggers
	if _, err := svc.ManageTriggers(root, []string{"x"}, nil); err != nil {
		t.Fatalf("ManageTriggers sqlite failed: %v", err)
	}

	// search
	if res, err := svc.SearchMemory("sqlite", "", 10); err != nil || len(res) == 0 {
		t.Fatalf("SearchMemory sqlite failed: %v results:%d", err, len(res))
	}

	// delete
	if err := svc.DeleteMemory("default://root/alias"); err != nil {
		t.Fatalf("DeleteMemory alias sqlite failed: %v", err)
	}
	if err := svc.DeleteMemory(root); err != nil {
		t.Fatalf("DeleteMemory root sqlite failed: %v", err)
	}
}
