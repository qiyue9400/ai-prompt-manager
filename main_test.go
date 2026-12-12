package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestAcquireNamedSingleInstance(t *testing.T) {
	mutexName := fmt.Sprintf(`Local\PromptStudio_Test_SingleInstance_%d`, time.Now().UnixNano())

	h1, ok1 := acquireNamedSingleInstance(mutexName)
	if !ok1 || h1 == 0 {
		t.Fatalf("first acquire should succeed, got handle=%v ok=%v", h1, ok1)
	}

	// Second acquisition while first handle is held must be rejected.
	h2, ok2 := acquireNamedSingleInstance(mutexName)
	if ok2 || h2 != 0 {
		if h2 != 0 {
			_ = windows.CloseHandle(h2)
		}
		_ = windows.CloseHandle(h1)
		t.Fatalf("second acquire should fail while mutex is held, got handle=%v ok=%v", h2, ok2)
	}

	// Release first mutex; subsequent acquisition must succeed again.
	if err := windows.CloseHandle(h1); err != nil {
		t.Fatalf("CloseHandle failed: %v", err)
	}

	h3, ok3 := acquireNamedSingleInstance(mutexName)
	if !ok3 || h3 == 0 {
		t.Fatalf("acquire after release should succeed, got handle=%v ok=%v", h3, ok3)
	}
	_ = windows.CloseHandle(h3)
}

func TestStoreCRUDTrashReorderAndBackup(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)

	p1, err := s.Create(PromptInput{Title: "First", Content: "Body 1", Category: "CatA", Pinned: true})
	if err != nil {
		t.Fatalf("Create p1 failed: %v", err)
	}
	p2, err := s.Create(PromptInput{Title: "Second", Content: "Body 2", Category: "CatB"})
	if err != nil {
		t.Fatalf("Create p2 failed: %v", err)
	}

	if got := s.List(); len(got) != 2 || got[0].ID != p2.ID || got[1].ID != p1.ID {
		t.Fatalf("unexpected list order after Create: %+v", got)
	}

	updated, err := s.Update(p1.ID, PromptInput{Title: "First Updated", Content: "Body 1b", Category: "CatA", Pinned: false})
	if err != nil || updated.Title != "First Updated" {
		t.Fatalf("Update failed: updated=%+v err=%v", updated, err)
	}

	reordered, err := s.Reorder([]string{p1.ID, p2.ID})
	if err != nil || len(reordered) != 2 || reordered[0].ID != p1.ID {
		t.Fatalf("Reorder failed: %+v err=%v", reordered, err)
	}

	if err := s.Delete(p2.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if len(s.List()) != 1 || len(s.ListTrash()) != 1 {
		t.Fatalf("unexpected counts after Delete: prompts=%d trash=%d", len(s.List()), len(s.ListTrash()))
	}

	restored, err := s.Restore(p2.ID)
	if err != nil || restored.ID != p2.ID {
		t.Fatalf("Restore failed: %+v err=%v", restored, err)
	}
	if len(s.List()) != 2 || len(s.ListTrash()) != 0 {
		t.Fatalf("unexpected counts after Restore: prompts=%d trash=%d", len(s.List()), len(s.ListTrash()))
	}

	// Reload from disk to verify persistence
	reloaded := NewStore(dir)
	if len(reloaded.List()) != 2 {
		t.Fatalf("reloaded store should have 2 prompts, got %d", len(reloaded.List()))
	}

	// Export backup
	backupName, err := reloaded.ExportBackup()
	if err != nil {
		t.Fatalf("ExportBackup failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, backupName)); err != nil {
		t.Fatalf("backup file not found: %v", err)
	}

	// Import batch
	n, err := reloaded.ImportBatch([]PromptInput{
		{Title: "", Content: ""},
		{Title: "Imported", Content: "Hello", Category: "Imp"},
	})
	if err != nil || n != 1 {
		t.Fatalf("ImportBatch expected 1, got n=%d err=%v", n, err)
	}

	// Trash permanent delete and empty
	if err := reloaded.Delete(p1.ID); err != nil {
		t.Fatalf("Delete p1 failed: %v", err)
	}
	if err := reloaded.PermanentDelete(p1.ID); err != nil {
		t.Fatalf("PermanentDelete failed: %v", err)
	}
	if len(reloaded.ListTrash()) != 0 {
		t.Fatalf("expected empty trash after PermanentDelete")
	}

	if err := reloaded.Delete(p2.ID); err != nil {
		t.Fatalf("Delete p2 failed: %v", err)
	}
	if err := reloaded.EmptyTrash(); err != nil {
		t.Fatalf("EmptyTrash failed: %v", err)
	}
	if len(reloaded.ListTrash()) != 0 {
		t.Fatalf("expected empty trash after EmptyTrash")
	}
}
