package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	promptsDataFile  = "prompts_data.json"
	promptsTrashFile = "prompts_trash.json"
)

type Prompt struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Category  string `json:"category"`
	Pinned    bool   `json:"pinned"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

type TrashPrompt struct {
	Prompt
	DeletedAt int64 `json:"deletedAt"`
}

type PromptInput struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Category string `json:"category"`
	Pinned   bool   `json:"pinned"`
}

type Store struct {
	mu          sync.Mutex
	promptsPath string
	trashPath   string
	prompts     []Prompt
	trash       []TrashPrompt
	seq         int64
}

func resolveDataDir() string {
	exePath, err := os.Executable()
	if err != nil {
		wd, _ := os.Getwd()
		return wd
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	return filepath.Dir(exePath)
}

func NewStore(dataDir string) *Store {
	s := &Store{
		promptsPath: filepath.Join(dataDir, promptsDataFile),
		trashPath:   filepath.Join(dataDir, promptsTrashFile),
		prompts:     []Prompt{},
		trash:       []TrashPrompt{},
	}
	s.load()
	return s
}

func (s *Store) load() {
	s.mu.Lock()
	defer s.mu.Unlock()

	if raw, err := os.ReadFile(s.promptsPath); err == nil && len(raw) > 0 {
		var list []Prompt
		if err := json.Unmarshal(raw, &list); err == nil && list != nil {
			s.prompts = list
		}
	}

	if raw, err := os.ReadFile(s.trashPath); err == nil && len(raw) > 0 {
		var list []TrashPrompt
		if err := json.Unmarshal(raw, &list); err == nil && list != nil {
			s.trash = list
		}
	}
}

func writeJSONAtomic(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err == nil {
		return nil
	}

	// On Windows (especially inside synced folders), Rename over an existing file
	// can fail if the target already exists or is momentarily locked.
	_ = os.Remove(path)
	if err := os.Rename(tmpPath, path); err == nil {
		return nil
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	_ = os.Remove(tmpPath)
	return nil
}

func (s *Store) savePromptsLocked() error {
	return writeJSONAtomic(s.promptsPath, s.prompts)
}

func (s *Store) saveTrashLocked() error {
	return writeJSONAtomic(s.trashPath, s.trash)
}

func (s *Store) nextID() string {
	s.seq++
	return fmt.Sprintf("p_%d_%d", time.Now().UnixMilli(), s.seq)
}

func (s *Store) List() []Prompt {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]Prompt, len(s.prompts))
	copy(out, s.prompts)
	return out
}

func (s *Store) ListTrash() []TrashPrompt {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]TrashPrompt, len(s.trash))
	copy(out, s.trash)
	return out
}

func (s *Store) InitialPromptsJSON() string {
	data, err := json.Marshal(s.List())
	if err != nil || len(data) == 0 {
		return "[]"
	}
	return string(data)
}

func (s *Store) InitialTrashJSON() string {
	data, err := json.Marshal(s.ListTrash())
	if err != nil || len(data) == 0 {
		return "[]"
	}
	return string(data)
}

func (s *Store) Create(in PromptInput) (Prompt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli()
	p := Prompt{
		ID:        s.nextID(),
		Title:     strings.TrimSpace(in.Title),
		Content:   in.Content,
		Category:  strings.TrimSpace(in.Category),
		Pinned:    in.Pinned,
		CreatedAt: now,
		UpdatedAt: now,
	}

	next := make([]Prompt, 0, len(s.prompts)+1)
	next = append(next, p)
	next = append(next, s.prompts...)
	s.prompts = next

	if err := s.savePromptsLocked(); err != nil {
		return Prompt{}, err
	}
	return p, nil
}

func (s *Store) Update(id string, in PromptInput) (Prompt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.prompts {
		if s.prompts[i].ID == id {
			s.prompts[i].Title = strings.TrimSpace(in.Title)
			s.prompts[i].Content = in.Content
			s.prompts[i].Category = strings.TrimSpace(in.Category)
			s.prompts[i].Pinned = in.Pinned
			s.prompts[i].UpdatedAt = time.Now().UnixMilli()
			updated := s.prompts[i]
			if err := s.savePromptsLocked(); err != nil {
				return Prompt{}, err
			}
			return updated, nil
		}
	}
	return Prompt{}, errors.New("prompt not found")
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := -1
	for i := range s.prompts {
		if s.prompts[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("prompt not found")
	}

	removed := s.prompts[idx]
	s.prompts = append(s.prompts[:idx], s.prompts[idx+1:]...)

	trashItem := TrashPrompt{
		Prompt:    removed,
		DeletedAt: time.Now().UnixMilli(),
	}
	nextTrash := make([]TrashPrompt, 0, len(s.trash)+1)
	nextTrash = append(nextTrash, trashItem)
	nextTrash = append(nextTrash, s.trash...)
	s.trash = nextTrash

	if err := s.savePromptsLocked(); err != nil {
		return err
	}
	return s.saveTrashLocked()
}

func (s *Store) Restore(id string) (Prompt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := -1
	for i := range s.trash {
		if s.trash[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Prompt{}, errors.New("trash item not found")
	}

	item := s.trash[idx].Prompt
	s.trash = append(s.trash[:idx], s.trash[idx+1:]...)

	for _, existing := range s.prompts {
		if existing.ID == item.ID {
			item.ID = s.nextID()
			break
		}
	}
	item.UpdatedAt = time.Now().UnixMilli()

	next := make([]Prompt, 0, len(s.prompts)+1)
	next = append(next, item)
	next = append(next, s.prompts...)
	s.prompts = next

	if err := s.savePromptsLocked(); err != nil {
		return Prompt{}, err
	}
	if err := s.saveTrashLocked(); err != nil {
		return Prompt{}, err
	}
	return item, nil
}

func (s *Store) PermanentDelete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	idx := -1
	for i := range s.trash {
		if s.trash[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("trash item not found")
	}

	s.trash = append(s.trash[:idx], s.trash[idx+1:]...)
	return s.saveTrashLocked()
}

func (s *Store) EmptyTrash() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.trash = []TrashPrompt{}
	return s.saveTrashLocked()
}

func (s *Store) Reorder(ids []string) ([]Prompt, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	byID := make(map[string]Prompt, len(s.prompts))
	for _, p := range s.prompts {
		byID[p.ID] = p
	}

	seen := make(map[string]bool, len(ids))
	reordered := make([]Prompt, 0, len(s.prompts))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		if p, ok := byID[id]; ok {
			reordered = append(reordered, p)
			seen[id] = true
		}
	}
	for _, p := range s.prompts {
		if !seen[p.ID] {
			reordered = append(reordered, p)
		}
	}

	s.prompts = reordered
	if err := s.savePromptsLocked(); err != nil {
		return nil, err
	}

	out := make([]Prompt, len(s.prompts))
	copy(out, s.prompts)
	return out, nil
}

func (s *Store) ImportBatch(items []PromptInput) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UnixMilli()
	imported := make([]Prompt, 0, len(items))
	for _, in := range items {
		title := strings.TrimSpace(in.Title)
		if title == "" && strings.TrimSpace(in.Content) == "" {
			continue
		}
		imported = append(imported, Prompt{
			ID:        s.nextID(),
			Title:     title,
			Content:   in.Content,
			Category:  strings.TrimSpace(in.Category),
			Pinned:    in.Pinned,
			CreatedAt: now,
			UpdatedAt: now,
		})
	}

	if len(imported) == 0 {
		return 0, nil
	}

	next := make([]Prompt, 0, len(imported)+len(s.prompts))
	next = append(next, imported...)
	next = append(next, s.prompts...)
	s.prompts = next

	if err := s.savePromptsLocked(); err != nil {
		return 0, err
	}
	return len(imported), nil
}

func (s *Store) ExportBackup() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	fileName := fmt.Sprintf("prompts_backup_%s.json", time.Now().Format("20060102_150405"))
	outPath := filepath.Join(filepath.Dir(s.promptsPath), fileName)
	if err := writeJSONAtomic(outPath, s.prompts); err != nil {
		return "", err
	}
	return fileName, nil
}
