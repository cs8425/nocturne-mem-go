package nocturnemem

import (
	"testing"
)

// runForStorages executes the provided test function against both the mock
// in-memory storage and an in-memory SQLite storage. The sqlite storage is
// opened and closed per run. The testFunc receives a `MemoryService` already
// wired to the storage.
func runForStorages(t *testing.T, testFunc func(t *testing.T, svc MemoryService)) {
	t.Helper()

	// Mock storage run
	t.Run("mock", func(t *testing.T) {
		storage := NewMockStorage()
		svc := NewMemoryService(storage)
		testFunc(t, svc)
	})

	// SQLite run
	t.Run("sqlite", func(t *testing.T) {
		storage := NewSQLiteStorage()
		if err := storage.Open("file::memory:?mode=memory&cache=shared"); err != nil {
			t.Fatalf("open sqlite: %v", err)
		}
		defer storage.Close()
		svc := NewMemoryService(storage)
		testFunc(t, svc)
	})
}

func TestCreateMemory_API(t *testing.T) {
	runForStorages(t, func(t *testing.T, svc MemoryService) {
		uri, err := svc.CreateMemory("", "ct", 0, "public", "a")
		if err != nil {
			t.Fatalf("CreateMemory failed: %v", err)
		}
		if uri == "" {
			t.Fatalf("CreateMemory returned empty uri")
		}

		// duplicate path
		if _, err := svc.CreateMemory("", "x", 0, "", "a"); err == nil {
			t.Fatalf("expected duplicate path error")
		}
	})
}

func TestReadMemory_API(t *testing.T) {
	runForStorages(t, func(t *testing.T, svc MemoryService) {
		uri, _ := svc.CreateMemory("", "hello", 0, "", "r")
		v, err := svc.ReadMemory(uri)
		if err != nil {
			t.Fatalf("ReadMemory failed: %v", err)
		}
		if v.Content != "hello" {
			t.Fatalf("ReadMemory content mismatch: %s", v.Content)
		}
	})
}

func TestUpdateMemory_API(t *testing.T) {
	runForStorages(t, func(t *testing.T, svc MemoryService) {
		root, _ := svc.CreateMemory("", "root", 0, "", "root")
		child, _ := svc.CreateMemory(root, "child-content", 1, "", "c1")

		// update content
		if err := svc.UpdateMemory(child, "child", "kid", "", nil, nil); err != nil {
			t.Fatalf("UpdateMemory replace failed: %v", err)
		}
		v, _ := svc.ReadMemory(child)
		if v.Content == "child-content" {
			t.Fatalf("expected updated content")
		}

		// update edge metadata
		p := 9
		d := "secret"
		if err := svc.UpdateMemory(child, "", "", "", &p, &d); err != nil {
			t.Fatalf("UpdateMemory metadata failed: %v", err)
		}
		v, _ = svc.ReadMemory(child)
		if v.Priority != 9 || v.Disclosure != "secret" {
			t.Fatalf("edge metadata not updated: %d %s", v.Priority, v.Disclosure)
		}
	})
}

func TestDeleteMemory_API(t *testing.T) {
	runForStorages(t, func(t *testing.T, svc MemoryService) {
		root, _ := svc.CreateMemory("", "r", 0, "", "root")
		child, _ := svc.CreateMemory(root, "c", 0, "", "child")

		if err := svc.DeleteMemory(child); err != nil {
			t.Fatalf("Delete child failed: %v", err)
		}
		if _, err := svc.ReadMemory(child); err == nil {
			t.Fatalf("expected read to fail after delete child")
		}

		if err := svc.DeleteMemory(root); err != nil {
			t.Fatalf("Delete root failed: %v", err)
		}
		if _, err := svc.ReadMemory(root); err == nil {
			t.Fatalf("expected read to fail after delete root")
		}
	})
}

func TestAddAlias_API(t *testing.T) {
	runForStorages(t, func(t *testing.T, svc MemoryService) {
		root, _ := svc.CreateMemory("", "body", 0, "", "root")
		alias := "default://root/alias1"
		if err := svc.AddAlias(alias, root, 5, "a"); err != nil {
			t.Fatalf("AddAlias failed: %v", err)
		}
		v, err := svc.ReadMemory(alias)
		if err != nil {
			t.Fatalf("Read alias failed: %v", err)
		}
		if v.Content != "body" || v.Priority != 5 {
			t.Fatalf("alias read mismatch")
		}
	})
}

func TestManageTriggers_API(t *testing.T) {
	runForStorages(t, func(t *testing.T, svc MemoryService) {
		root, _ := svc.CreateMemory("", "t", 0, "", "root")
		k, err := svc.ManageTriggers(root, []string{"x", "y"}, nil)
		if err != nil {
			t.Fatalf("ManageTriggers add failed: %v", err)
		}
		if len(k) != 2 {
			t.Fatalf("expected 2 keywords")
		}
		k2, err := svc.ManageTriggers(root, nil, []string{"x"})
		if err != nil {
			t.Fatalf("ManageTriggers remove failed: %v", err)
		}
		if len(k2) != 1 {
			t.Fatalf("expected 1 keyword after remove")
		}
	})
}

func TestSearchMemory_API(t *testing.T) {
	runForStorages(t, func(t *testing.T, svc MemoryService) {
		_, _ = svc.CreateMemory("", "apple pie", 0, "", "a1")
		_, _ = svc.CreateMemory("", "banana", 0, "", "b1")
		_, _ = svc.CreateMemory("", "apple tart", 0, "", "a2")

		res, err := svc.SearchMemory("apple", "", 10)
		if err != nil {
			t.Fatalf("SearchMemory failed: %v", err)
		}
		if len(res) < 2 {
			t.Fatalf("expected at least 2 results, got %d", len(res))
		}

		// limit
		res2, _ := svc.SearchMemory("apple", "", 1)
		if len(res2) != 1 {
			t.Fatalf("expected limit 1")
		}
	})
}
