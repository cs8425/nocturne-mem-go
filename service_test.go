package nocturnemem

import (
	"os"
	"testing"

	_ "github.com/ncruces/go-sqlite3/driver"
)

func TestMemoryServiceCRUD(t *testing.T) {
	storage := NewSQLiteStorage()
	if err := storage.Open("file::memory:?mode=memory&cache=shared"); err != nil {
		t.Fatal(err)
	}
	defer storage.Close()

	svc := NewMemoryService(storage)

	rootURI, err := svc.CreateMemory("", "hello world", 10, "public", "root")
	if err != nil {
		t.Fatal(err)
	}

	view, err := svc.ReadMemory(rootURI)
	if err != nil {
		t.Fatal(err)
	}
	if view.Content != "hello world" {
		t.Fatalf("expected content %q got %q", "hello world", view.Content)
	}
	if view.Priority != 0 {
		t.Fatalf("expected root priority 0 got %d", view.Priority)
	}

	if err := svc.UpdateMemory(rootURI, "world", "sqlite", " !!!", nil, nil); err != nil {
		t.Fatal(err)
	}

	view, err = svc.ReadMemory(rootURI)
	if err != nil {
		t.Fatal(err)
	}
	if view.Content != "hello sqlite !!!" {
		t.Fatalf("expected updated content, got %q", view.Content)
	}

	aliasURI := "default://root/alias"
	if err := svc.AddAlias(aliasURI, rootURI, 5, "alias"); err != nil {
		t.Fatal(err)
	}

	aliasView, err := svc.ReadMemory(aliasURI)
	if err != nil {
		t.Fatal(err)
	}
	if aliasView.Content != "hello sqlite !!!" {
		t.Fatalf("expected alias content to mirror source, got %q", aliasView.Content)
	}
	if aliasView.Priority != 5 {
		t.Fatalf("expected alias priority 5 got %d", aliasView.Priority)
	}
	if len(aliasView.Aliases) == 0 {
		t.Fatal("expected alias to report source alias")
	}

	results, err := svc.SearchMemory("sqlite", "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) == 0 {
		t.Fatal("expected search to return at least one result")
	}

	keywords, err := svc.ManageTriggers(rootURI, []string{"todo", "note"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(keywords) != 2 {
		t.Fatalf("expected 2 triggers, got %d", len(keywords))
	}

	if err := svc.DeleteMemory(aliasURI); err != nil {
		t.Fatal(err)
	}

	if err := svc.DeleteMemory(rootURI); err != nil {
		t.Fatal(err)
	}

	if _, err := svc.ReadMemory(rootURI); err == nil {
		t.Fatal("expected original memory to be deleted")
	}

	if err := os.Remove("test.db"); err == nil {
		t.Log("cleaned test database file")
	}
}
