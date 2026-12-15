package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	plugins "github.com/goharbormaster/harbormaster/pkg/plugins"
)

func TestSchema(t *testing.T) {
	b := &TemplateBarrelman{}
	schema, err := b.GetSchema()
	if err != nil {
		t.Fatal(err)
	}
	if len(schema) == 0 {
		t.Fatal("schema is empty")
	}
	for _, f := range schema {
		if f.Hint == "" {
			t.Errorf("field %q has no Hint", f.Key)
		}
	}
}

func TestInitRequiresEndpoint(t *testing.T) {
	b := &TemplateBarrelman{}
	if err := b.Init(map[string]string{}); err == nil {
		t.Fatal("Init without endpoint must fail")
	}
}

func TestNotifyPostsAlert(t *testing.T) {
	var gotBody []byte
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	b := &TemplateBarrelman{}
	if err := b.Init(map[string]string{"endpoint": srv.URL, "token": "secret-token"}); err != nil {
		t.Fatal(err)
	}
	err := b.Notify(plugins.Alert{
		Event:    "job.failed",
		Severity: "critical",
		Title:    "Deploy failed",
		Body:     "boom",
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer secret-token" {
		t.Fatalf("Authorization = %q, want Bearer secret-token", gotAuth)
	}
	var alert plugins.Alert
	if err := json.Unmarshal(gotBody, &alert); err != nil {
		t.Fatal(err)
	}
	if alert.Title != "Deploy failed" || !strings.Contains(string(gotBody), "job.failed") {
		t.Fatalf("posted alert = %+v", alert)
	}
}
