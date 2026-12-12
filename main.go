package main

import (
	_ "embed"
	"strings"

	"github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

//go:embed ui.html
var uiHTML string

func main() {
	mutexHandle, ok := acquireSingleInstance()
	if !ok {
		focusExistingWindow()
		return
	}
	if mutexHandle != 0 {
		defer windows.CloseHandle(mutexHandle)
	}

	dataDir := resolveDataDir()
	store := NewStore(dataDir)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  appWindowTitle,
			Width:  980,
			Height: 740,
			IconId: embeddedIconResID,
			Center: true,
		},
	})
	if w == nil {
		return
	}
	defer w.Destroy()

	setWindowIcon(uintptr(w.Window()), dataDir)

	_ = w.Bind("nativeListPrompts", func() []Prompt {
		return store.List()
	})
	_ = w.Bind("nativeCreatePrompt", func(in PromptInput) (Prompt, error) {
		return store.Create(in)
	})
	_ = w.Bind("nativeUpdatePrompt", func(id string, in PromptInput) (Prompt, error) {
		return store.Update(id, in)
	})
	_ = w.Bind("nativeDeletePrompt", func(id string) error {
		return store.Delete(id)
	})
	_ = w.Bind("nativeReorderPrompts", func(ids []string) ([]Prompt, error) {
		return store.Reorder(ids)
	})
	_ = w.Bind("nativeImportPrompts", func(items []PromptInput) (int, error) {
		return store.ImportBatch(items)
	})
	_ = w.Bind("nativeExportBackup", func() (string, error) {
		return store.ExportBackup()
	})
	_ = w.Bind("nativeCopyText", func(text string) error {
		return copyToClipboard(text)
	})
	_ = w.Bind("nativeListTrash", func() []TrashPrompt {
		return store.ListTrash()
	})
	_ = w.Bind("nativeRestorePrompt", func(id string) (Prompt, error) {
		return store.Restore(id)
	})
	_ = w.Bind("nativePermanentDeletePrompt", func(id string) error {
		return store.PermanentDelete(id)
	})
	_ = w.Bind("nativeEmptyTrash", func() error {
		return store.EmptyTrash()
	})

	rendered := strings.Replace(uiHTML, "/*__INITIAL_PROMPTS__*/[]", store.InitialPromptsJSON(), 1)
	rendered = strings.Replace(rendered, "/*__INITIAL_TRASH__*/[]", store.InitialTrashJSON(), 1)
	w.SetHtml(rendered)
	w.Run()
}
