package protocol

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"
)

func roundTrip[T any](t *testing.T, in T) T {
	t.Helper()
	b, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("marshal %T: %v", in, err)
	}
	var out T
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&out); err != nil {
		t.Fatalf("unmarshal %T: %v", in, err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("mismatch for %T:\n got: %+v\nwant: %+v", in, out, in)
	}
	return out
}

func TestCoreDTOsJSONRoundTrip(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	name := "Renamed"
	roundTrip(t, HealthResponse{Status: "ok", Version: "0.1.0"})
	roundTrip(t, ModelInfo{ID: "gemini-2.5-pro", Provider: "gemini", Name: "Gemini 2.5 Pro", SupportsTools: true})
	roundTrip(t, App{ID: "app_1", Name: "Demo", Version: "0.1.0", Entry: "index.html", CreatedAt: now, UpdatedAt: now})
	roundTrip(t, CreateAppRequest{Name: "Demo", Entry: "index.html"})
	roundTrip(t, UpdateAppRequest{Name: &name})
	roundTrip(t, FileEntry{Path: "index.html", SizeBytes: 42, SHA256: "abc", UpdatedAt: &now})
	roundTrip(t, FileContent{Path: "index.html", Content: "<h1>hi</h1>", Encoding: FileEncodingUTF8})
	roundTrip(t, FileContent{Path: "icon.bin", Content: "AAEC", Encoding: FileEncodingBase64})
	roundTrip(t, Snapshot{ID: "snap_1", AppID: "app_1", Message: "init", RootHash: "h1", CreatedAt: now})
	roundTrip(t, FileDiff{Path: "index.html", Status: "modified", Patch: "@@ -1 +1 @@"})
	roundTrip(t, BundleMeta{ID: "bun_1", AppID: "app_1", Version: "0.1.0", SHA256: "xyz", SizeBytes: 100, CreatedAt: now})
	got := roundTrip(t, APIError{Code: ErrNotFound, Message: "app not found", Details: map[string]any{"id": "app_1"}})
	if got.Error() != "NOT_FOUND: app not found" {
		t.Fatalf("unexpected Error(): %q", got.Error())
	}
}

func TestManifestExampleRoundTrip(t *testing.T) {
	raw, err := os.ReadFile("../../../api/examples/manifest.example.json")
	if err != nil {
		t.Fatalf("read example manifest: %v", err)
	}
	var m Manifest
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("decode example manifest: %v", err)
	}
	if m.Version != "0.1" || m.AppVersion != "0.1.0" || m.ID != "com.example.water-tracker" || m.Entry != "index.html" {
		t.Fatalf("unexpected manifest fields: %+v", m)
	}
	roundTrip(t, m)
}
