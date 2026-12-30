package notify

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestChannelsAndStorage(t *testing.T) {
	cfg := Config{path: filepath.Join(t.TempDir(), "notify.yaml")}
	if len(cfg.Send(Message{})) == 0 {
		t.Fatal("empty config succeeded")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Error(r.Method)
		}
		if r.URL.Path == "/bad" {
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	cfg.Webhook = &WebhookConfig{Enabled: true, URL: srv.URL}
	if errs := cfg.Send(Message{}); len(errs) != 0 {
		t.Fatal(errs)
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(cfg.path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		t.Fatal(info.Mode())
	}
	stale := cfg
	cfg.Webhook.URL += "/bad"
	if len(cfg.Send(Message{})) == 0 {
		t.Fatal("failed hook succeeded")
	}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	if err := stale.Save(); err == nil {
		t.Fatal("concurrent change overwritten")
	}
}
