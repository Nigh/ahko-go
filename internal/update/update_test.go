package update

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.beta", -1},
		{"1.0.0-beta.2", "1.0.0-beta.11", -1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"2.1.0+one", "2.1.0+two", 0},
		{"10.0.0", "2.99.99", 1},
	}
	for _, tt := range tests {
		got, err := CompareVersions(tt.a, tt.b)
		if err != nil || got != tt.want {
			t.Errorf("CompareVersions(%q, %q) = %d, %v; want %d", tt.a, tt.b, got, err, tt.want)
		}
	}
	for _, s := range []string{"1.0", "01.0.0", "1.0.0-01", "1.0.0+", "v1.0.0"} {
		if _, err := CompareVersions(s, "1.0.0"); err == nil {
			t.Errorf("CompareVersions(%q) accepted invalid SemVer", s)
		}
	}
}

func TestCheckDoesNotOfferDowngrade(t *testing.T) {
	body := `{"version":"1.2.0","assets":[{"goos":"windows","goarch":"amd64","url":"https://example.test/ahko.zip","sha256":"` + strings.Repeat("a", 64) + `"}]}`
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
	defer server.Close()
	result, err := Check(context.Background(), server.Client(), server.URL, "1.3.0", "windows", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if result.Available {
		t.Fatal("downgrade marked available")
	}
	if result.Asset.GOOS != "windows" || result.Asset.GOARCH != "amd64" {
		t.Fatalf("wrong asset: %#v", result.Asset)
	}
}
func TestRequestsRejectHTTPSDowngradeRedirects(t *testing.T) {
	insecure := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("followed redirect to HTTP")
	}))
	defer insecure.Close()
	redirect := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, insecure.URL, http.StatusFound)
	}))
	defer redirect.Close()

	if _, err := Check(context.Background(), redirect.Client(), redirect.URL, "1.0.0", "windows", "amd64"); err == nil {
		t.Fatal("Check followed HTTPS downgrade redirect")
	}
	err := Download(context.Background(), redirect.Client(), Asset{
		URL: redirect.URL, SHA256: strings.Repeat("0", 64),
	}, filepath.Join(t.TempDir(), "release.zip"))
	if err == nil {
		t.Fatal("Download followed HTTPS downgrade redirect")
	}
}

func TestVerifyFileRejectsHashMismatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, []byte("content"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(path, strings.Repeat("0", 64)); err == nil {
		t.Fatal("hash mismatch accepted")
	}
}

func TestExtractExecutable(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "release.zip")
	want := []byte{0, 1, 2, 255, 'a', 'h', 'k', 'o'}
	writeZip(t, archive, zipEntry{name: "ahko.exe", data: want})
	dst := filepath.Join(dir, "ahko.exe")
	if err := ExtractExecutable(archive, dst); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("extracted bytes %v; want %v", got, want)
	}
}

func TestExtractExecutableRejectsUnsafeArchives(t *testing.T) {
	tests := []struct {
		name    string
		entries []zipEntry
	}{
		{"traversal", []zipEntry{{name: "../ahko.exe", data: []byte("bad")}}},
		{"nested", []zipEntry{{name: "bin/ahko.exe", data: []byte("bad")}}},
		{"duplicate", []zipEntry{{name: "ahko.exe", data: []byte("one")}, {name: "ahko.exe", data: []byte("two")}}},
		{"oversized", []zipEntry{{name: "ahko.exe", data: []byte(strings.Repeat("x", maxExecutableSize+1))}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			archive := filepath.Join(t.TempDir(), "release.zip")
			writeZip(t, archive, tt.entries...)
			if err := ExtractExecutable(archive, filepath.Join(t.TempDir(), "out.exe")); err == nil {
				t.Fatal("unsafe archive accepted")
			}
		})
	}
}

type zipEntry struct {
	name string
	data []byte
}

func writeZip(t *testing.T, path string, entries ...zipEntry) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, entry := range entries {
		w, err := zw.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(entry.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}
func TestDownloadLimitsUnknownLength(t *testing.T) {
	client := &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK, Status: "200 OK", Request: req, ContentLength: -1,
			Body: io.NopCloser(io.LimitReader(repeatReader{}, maxUpdateArchiveSize+1)),
		}, nil
	})}
	dst := filepath.Join(t.TempDir(), "release.zip")
	asset := Asset{URL: "https://example.test/release.zip", SHA256: strings.Repeat("0", 64)}
	err := Download(context.Background(), client, asset, dst)
	if err == nil || !strings.Contains(err.Error(), "exceeds 40 MiB") {
		t.Fatalf("Download error = %v; want archive size error", err)
	}
	if _, err := os.Stat(dst); !os.IsNotExist(err) {
		t.Fatalf("partial archive remains: %v", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type repeatReader struct{}

func (repeatReader) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}
