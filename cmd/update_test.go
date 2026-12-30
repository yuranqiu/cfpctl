package cmd

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yuranqiu/cfpctl/data"
	"github.com/yuranqiu/cfpctl/internal/model"
	"github.com/yuranqiu/cfpctl/internal/store"
)

func snapshot(t *testing.T, omit string) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	names, err := fs.Glob(data.FS, "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range names {
		if name == omit {
			continue
		}
		f, err := w.Create("cfpctl-data-main/" + name)
		if err != nil {
			t.Fatal(err)
		}
		_, err = fmt.Fprintf(f, "- name: Offline\n  slug: fixture-%d\n  fields: [ai]\n  homepage: https://example.org\n  cycles:\n    - deadline: '2027-01-01T12:00:00Z'\n", i)
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestUpdateAndRead(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"XDG_CONFIG_HOME", "APPDATA", "HOME"} {
		t.Setenv(key, root)
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "cfpctl", store.CacheName)
	good, bad := snapshot(t, ""), snapshot(t, "ai.yaml")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Write(good)
		case "/partial":
			w.Write(bad)
		case "/invalid":
			w.Write([]byte("broken"))
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	if err := updateData(path, server.URL+"/ok", false); err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []string{"/partial", "/invalid", "/404"} {
		if err := updateData(path, server.URL+endpoint, true); err == nil {
			t.Fatal(endpoint)
		}
	}
	if err := updateData(path, server.URL+"/404", false); err != nil {
		t.Fatal(err)
	}
	s, err := store.New()
	if err != nil {
		t.Fatal(err)
	}
	if s.GetBySlug("Fixture-0") == nil || s.GetBySlug("fixture") != nil || s.GetBySlug("") != nil {
		t.Fatal("unexpected cache or ambiguous lookup")
	}
	if err := os.WriteFile(path, bad, 0600); err != nil {
		t.Fatal(err)
	}
	s, err = store.New()
	if err != nil || s.GetBySlug("cvpr") == nil {
		t.Fatal("embedded fallback unavailable")
	}
}

func TestAliasesAndWindows(t *testing.T) {
	for alias, target := range map[string]string{"up": "upcoming", "s": "search", "tl": "timeline", "w": "watch", "wl": "watchlist"} {
		got, _, err := rootCmd.Find([]string{alias})
		if err != nil || got.Name() != target {
			t.Fatalf("%s: %v", alias, err)
		}
	}
	if upcomingCmd.Flags().Lookup("year") == nil {
		t.Fatal("missing year flag")
	}
	for _, invalid := range []string{"0d", "-1d", "1x", "1d2d", "30", "9999999999y", "2h"} {
		if _, err := parseWithin(invalid); err == nil {
			t.Fatal(invalid)
		}
	}
	if days, err := parseWithin("6m"); err != nil || days != 180 {
		t.Fatal(days, err)
	}
}

func TestDiffTracksAbstractAndSkipsExpiry(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	old := snapshotEntry{Slug: "example", Deadline: "2027-01-01T12:00:00Z"}
	next := old
	next.Abstract = "2026-12-30T12:00:00Z"
	changes := compareSnapshots([]snapshotEntry{old, {Slug: "past", Deadline: "2026-01-01T12:00:00Z"}}, []snapshotEntry{next}, now)
	if len(changes) != 1 || !strings.Contains(changes[0].track, "abstract") {
		t.Fatalf("%+v", changes)
	}
}

func TestShowYearUsesEditionBeforeCalendarYear(t *testing.T) {
	cycle := model.ParsedCycle{Name: "2027 Research Cycle 1", Tracks: []model.ParsedTrack{
		{Deadline: time.Date(2026, 7, 26, 23, 59, 59, 0, model.AoE)},
	}}
	if len(tracksByYear(cycle, 2027)) != 1 || len(tracksByYear(cycle, 2026)) != 0 {
		t.Fatal("mixed edition and calendar year")
	}
	cycle.Name = "Research Round 1"
	if len(tracksByYear(cycle, 2026)) != 1 {
		t.Fatal("missing calendar-year fallback")
	}
}
