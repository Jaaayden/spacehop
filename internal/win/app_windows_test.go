package win

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"spacehop/internal/config"
	"spacehop/internal/i18n"
)

func newTestApp(t *testing.T, cfg *config.Config) *App {
	t.Helper()
	a := &App{}
	a.current.Store(cfg)
	ApplyLanguage(cfg)
	return a
}

func takeNotices(a *App) []notice {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := append([]notice(nil), a.notices...)
	a.notices = nil
	return out
}

func TestReloadData(t *testing.T) {
	base := config.Default()
	base.Language = "zh"
	data, err := json.MarshalIndent(base, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	// 1. Legacy config missing "noUpdateCheck" must not trigger reload or notice.
	legacy := bytes.ReplaceAll(data, []byte("  \"noUpdateCheck\": false,\n"), nil)
	a := newTestApp(t, base)
	if a.reloadData(legacy, true) {
		t.Fatal("expected legacy config without noUpdateCheck not to reload")
	}
	if ns := takeNotices(a); len(ns) != 0 {
		t.Fatalf("expected no notices for legacy config, got %+v", ns)
	}

	// 2. CRLF/reformatted JSON must not trigger reload or notice.
	crlf := bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n"))
	if a.reloadData(crlf, true) {
		t.Fatal("expected CRLF-only diff not to reload")
	}
	if ns := takeNotices(a); len(ns) != 0 {
		t.Fatalf("expected no notices for CRLF diff, got %+v", ns)
	}

	// 3. Real change triggers reload and updates current config.
	updated := *base
	updated.Timing.HintDelayMs = base.Timing.HintDelayMs + 100
	updatedBytes, err := json.MarshalIndent(&updated, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if !a.reloadData(updatedBytes, true) {
		t.Fatal("expected real config change to reload")
	}
	if got := a.Config().Timing.HintDelayMs; got != updated.Timing.HintDelayMs {
		t.Fatalf("HintDelayMs = %d, want %d", got, updated.Timing.HintDelayMs)
	}
	ns := takeNotices(a)
	if len(ns) != 1 || ns[0].text != i18n.T("已重新载入配置文件") {
		t.Fatalf("unexpected notices after reload: %+v", ns)
	}

	// 4. Invalid JSON notifies once and keeps the active config intact.
	if a.reloadData([]byte("{invalid"), true) {
		t.Fatal("expected invalid JSON not to reload")
	}
	if got := a.Config().Timing.HintDelayMs; got != updated.Timing.HintDelayMs {
		t.Fatalf("active config changed on invalid JSON: got %d", got)
	}
	ns = takeNotices(a)
	if len(ns) != 1 || !strings.Contains(ns[0].text, i18n.T("配置文件被改动了，但内容有问题，仍在使用原来的配置：")) {
		t.Fatalf("unexpected notices on invalid JSON: %+v", ns)
	}
}

func TestReloadIfChanged(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SPACEHOP_DIR", dir)

	base := config.Default()
	base.Language = "zh"
	if err := base.Normalize(); err != nil {
		t.Fatal(err)
	}
	data, err := json.MarshalIndent(base, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	// Write a config missing "noUpdateCheck" AND missing a binding "id" (so Parse generates a random ID).
	legacy := bytes.ReplaceAll(data, []byte("  \"noUpdateCheck\": false,\n"), nil)
	firstID := `"id": "` + base.Bindings[0].ID + `",`
	legacy = bytes.Replace(legacy, []byte(firstID+"\n    "), nil, 1)
	if err := os.WriteFile(config.Path(), legacy, 0o644); err != nil {
		t.Fatal(err)
	}

	parsed, err := config.Parse(legacy)
	if err != nil {
		t.Fatal(err)
	}
	a := newTestApp(t, parsed)

	last, err := os.ReadFile(config.Path())
	if err != nil {
		t.Fatal(err)
	}
	hasLast := true

	// Writing an unrelated file like stats.json must not reload even when config.json
	// has normalized fields (like a missing binding id or missing noUpdateCheck).
	if err := os.WriteFile(filepath.Join(dir, "stats.json"), []byte(`{"total":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if a.reloadIfChanged(&last, &hasLast) {
		t.Fatal("expected unrelated stats.json write not to trigger reload")
	}
	if ns := takeNotices(a); len(ns) != 0 {
		t.Fatalf("unexpected notices on unrelated file write: %+v", ns)
	}

	// Reformatting config.json (e.g. CRLF) updates last snapshot without reloading.
	crlf := bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n"))
	if err := os.WriteFile(config.Path(), crlf, 0o644); err != nil {
		t.Fatal(err)
	}
	parsedFromData, err := config.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	a.current.Store(parsedFromData)
	if a.reloadIfChanged(&last, &hasLast) {
		t.Fatal("expected CRLF-only change not to trigger reload")
	}
	if !bytes.Equal(last, crlf) {
		t.Fatal("expected last snapshot to update to current file bytes")
	}
	if ns := takeNotices(a); len(ns) != 0 {
		t.Fatalf("unexpected notices on CRLF-only change: %+v", ns)
	}

	// Modifying an actual value reloads once, and a subsequent stats.json write does not re-trigger.
	changed := *parsedFromData
	changed.NoUpdateCheck = true
	changedBytes, err := json.MarshalIndent(&changed, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.Path(), changedBytes, 0o644); err != nil {
		t.Fatal(err)
	}
	if !a.reloadIfChanged(&last, &hasLast) {
		t.Fatal("expected real config change to trigger reload")
	}
	if !a.Config().NoUpdateCheck {
		t.Fatal("expected NoUpdateCheck to become true")
	}
	if ns := takeNotices(a); len(ns) != 1 || ns[0].text != i18n.T("已重新载入配置文件") {
		t.Fatalf("unexpected notices after real config change: %+v", ns)
	}

	if err := os.WriteFile(filepath.Join(dir, "stats.json"), []byte(`{"total":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if a.reloadIfChanged(&last, &hasLast) {
		t.Fatal("expected second unrelated file write not to reload")
	}
	if ns := takeNotices(a); len(ns) != 0 {
		t.Fatalf("unexpected notices on second unrelated file write: %+v", ns)
	}

	// Invalid JSON notifies once, and subsequent unrelated writes do not repeat the error notice.
	if err := os.WriteFile(config.Path(), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if a.reloadIfChanged(&last, &hasLast) {
		t.Fatal("expected invalid JSON not to reload")
	}
	if ns := takeNotices(a); len(ns) != 1 || !strings.Contains(ns[0].text, i18n.T("配置文件被改动了，但内容有问题，仍在使用原来的配置：")) {
		t.Fatalf("unexpected notices on first invalid JSON: %+v", ns)
	}
	if err := os.WriteFile(filepath.Join(dir, "stats.json"), []byte(`{"total":3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if a.reloadIfChanged(&last, &hasLast) {
		t.Fatal("expected unrelated write while config is invalid not to repeat error")
	}
	if ns := takeNotices(a); len(ns) != 0 {
		t.Fatalf("unexpected repeated notices on unrelated write: %+v", ns)
	}
}
