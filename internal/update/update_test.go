package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func signed(t *testing.T, version, key, name string, body []byte) (string, []byte, []byte) {
	t.Helper()
	pub, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(body)
	m := manifest{Version: version, Assets: map[string]asset{key: {Name: name, Size: int64(len(body)), SHA256: hex.EncodeToString(h[:])}}}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	sig := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(private, raw)) + "\n")
	return base64.StdEncoding.EncodeToString(pub), raw, sig
}
func TestManifestAndVersion(t *testing.T) {
	key, raw, sig := signed(t, "1.12.3", "mac", "player.zip", []byte("archive"))
	if _, _, err := verify(raw, sig, key, "mac", "player.zip"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := verify(raw[:len(raw)-1], sig, key, "mac", "player.zip"); err == nil {
		t.Fatal("modified manifest accepted")
	}
	if _, _, err := verify(raw, sig, key, "mac", "other.zip"); err == nil {
		t.Fatal("wrong platform asset accepted")
	}
	for _, tc := range []struct {
		v            string
		newer, valid bool
	}{
		{"1.12.3", true, true}, {"1.2.10", true, true}, {"1.2.4", false, true}, {"1.2.3", false, true}, {"1.02.10", false, false}, {"v1.3.0", false, false}, {"2.0.0-beta", false, false}, {"1.2.3/../../bin", false, false},
	} {
		n, err := newer(tc.v, "1.2.4")
		if n != tc.newer || (err == nil) != tc.valid {
			t.Errorf("version %s -> %v,%v", tc.v, n, err)
		}
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (r roundTrip) RoundTrip(q *http.Request) (*http.Response, error) { return r(q) }
func TestDownloadAndReuseVerifiedArchive(t *testing.T) {
	k, n := platform()
	if k == "" {
		t.Skip("desktop platform only")
	}
	payload := []byte("release contents")
	pub, raw, sig := signed(t, "1.10.0", k, n, payload)
	c, v, p := client, Version, PublicKey
	defer func() { client = c; Version = v; PublicKey = p }()
	Version = "1.9.9"
	PublicKey = pub
	corrupt := true
	requests := 0
	client = &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		var data []byte
		switch req.URL.String() {
		case releases + "/latest/download/update.json":
			data = raw
		case releases + "/latest/download/update.json.sig":
			data = sig
		case releases + "/download/v1.10.0/" + n:
			data = payload
			requests++
			if corrupt {
				data = []byte("wrong content")
			}
		default:
			return nil, fmt.Errorf("unexpected URL %s", req.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data)), Header: http.Header{}}, nil
	})}
	m := &Manager{ctx: context.Background(), cache: t.TempDir()}
	if _, _, err := m.fetch(); err == nil {
		t.Fatal("accepted corrupt archive")
	}
	if _, err := os.Stat(filepath.Join(m.cache, "update.zip")); !os.IsNotExist(err) {
		t.Fatalf("partial update left behind: %v", err)
	}
	corrupt = false
	for i := 0; i < 2; i++ {
		if v, ok, err := m.fetch(); err != nil || !ok || v != "1.10.0" {
			t.Fatalf("fetch %s %v %v", v, ok, err)
		}
	}
	if requests != 2 {
		t.Fatalf("downloaded %d archives, want 2 (failed, successful, then cached)", requests)
	}
	Version = "2.0.0"
	if _, ok, err := m.fetch(); err != nil || ok {
		t.Fatalf("downgrade %v %v", ok, err)
	}
}
func TestReleaseZipPaths(t *testing.T) {
	for _, entry := range []string{"Release/../outside", "/Release/app", "Release/back\\slash", "Other/file", "Release/bin:ads"} {
		var b bytes.Buffer
		w := zip.NewWriter(&b)
		f, err := w.Create(entry)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(f, "data")
		w.Close()
		reader, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
		if err != nil {
			continue
		}
		if err := extract(reader, t.TempDir(), "Release"); err == nil {
			t.Errorf("accepted invalid archive path %q", entry)
		}
	}
}
func putStaged(t *testing.T, cache, version string, archive []byte) {
	t.Helper()
	k, n := platform()
	pub, raw, sig := signed(t, version, k, n, archive)
	original := PublicKey
	PublicKey = pub
	t.Cleanup(func() { PublicKey = original })
	for name, b := range map[string][]byte{"update.zip": archive, "update.json": raw, "update.json.sig": sig} {
		if err := os.WriteFile(filepath.Join(cache, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
}
func TestHashCopyBoundary(t *testing.T) {
	b := []byte("exact")
	h := sha256.Sum256(b)
	a := asset{Size: int64(len(b)), SHA256: hex.EncodeToString(h[:])}
	for _, text := range []string{"", "short", "exactextra"} {
		if hashCopy(io.Discard, strings.NewReader(text), a) == nil {
			t.Fatalf("accepted %q", text)
		}
	}
}
