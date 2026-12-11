package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxManifestSize      = 1 << 20
	maxExecutableSize    = 32 << 20
	maxUpdateArchiveSize = 40 << 20
)

type Asset struct {
	GOOS   string `json:"goos"`
	GOARCH string `json:"goarch"`
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

type Manifest struct {
	Version   string  `json:"version"`
	Changelog string  `json:"changelog"`
	Assets    []Asset `json:"assets"`
}

type Result struct {
	Manifest  Manifest
	Asset     Asset
	Available bool
}

// CompareVersions compares valid SemVer 2.0 versions. Build metadata is ignored.
func CompareVersions(a, b string) (int, error) {
	av, err := parseVersion(a)
	if err != nil {
		return 0, fmt.Errorf("invalid version %q: %w", a, err)
	}
	bv, err := parseVersion(b)
	if err != nil {
		return 0, fmt.Errorf("invalid version %q: %w", b, err)
	}
	for i := range av.core {
		if c := compareNumeric(av.core[i], bv.core[i]); c != 0 {
			return c, nil
		}
	}
	if len(av.pre) == 0 || len(bv.pre) == 0 {
		switch {
		case len(av.pre) == 0 && len(bv.pre) == 0:
			return 0, nil
		case len(av.pre) == 0:
			return 1, nil
		default:
			return -1, nil
		}
	}
	for i := 0; i < len(av.pre) && i < len(bv.pre); i++ {
		x, y := av.pre[i], bv.pre[i]
		xn, yn := isNumeric(x), isNumeric(y)
		switch {
		case xn && yn:
			if c := compareNumeric(x, y); c != 0 {
				return c, nil
			}
		case xn:
			return -1, nil
		case yn:
			return 1, nil
		default:
			if x < y {
				return -1, nil
			}
			if x > y {
				return 1, nil
			}
		}
	}
	if len(av.pre) < len(bv.pre) {
		return -1, nil
	}
	if len(av.pre) > len(bv.pre) {
		return 1, nil
	}
	return 0, nil
}

type version struct {
	core [3]string
	pre  []string
}

func parseVersion(s string) (version, error) {
	var v version
	if s == "" {
		return v, errors.New("empty version")
	}
	main, build, hasBuild := strings.Cut(s, "+")
	if hasBuild {
		if build == "" || strings.Contains(build, "+") || !validIdentifiers(build, false) {
			return v, errors.New("invalid build metadata")
		}
	}
	main, pre, hasPre := strings.Cut(main, "-")
	if hasPre {
		if pre == "" || !validIdentifiers(pre, true) {
			return v, errors.New("invalid prerelease")
		}
		v.pre = strings.Split(pre, ".")
	}
	parts := strings.Split(main, ".")
	if len(parts) != 3 {
		return v, errors.New("version must have three core numbers")
	}
	for i, part := range parts {
		if part == "" || (len(part) > 1 && part[0] == '0') || !allDigits(part) {
			return v, errors.New("invalid core number")
		}
		v.core[i] = part
	}
	return v, nil
}

func validIdentifiers(s string, prerelease bool) bool {
	for _, id := range strings.Split(s, ".") {
		if id == "" {
			return false
		}
		numeric := true
		for i := 0; i < len(id); i++ {
			c := id[i]
			if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '-') {
				return false
			}
			if c < '0' || c > '9' {
				numeric = false
			}
		}
		if prerelease && numeric && len(id) > 1 && id[0] == '0' {
			return false
		}
	}
	return true
}

func allDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func isNumeric(s string) bool { return allDigits(s) }

func compareNumeric(a, b string) int {
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func Check(ctx context.Context, client *http.Client, manifestURL, currentVersion, goos, goarch string) (Result, error) {
	var result Result
	if client == nil {
		return result, errors.New("HTTP client is required")
	}
	if _, err := parseVersion(currentVersion); err != nil {
		return result, fmt.Errorf("invalid current version: %w", err)
	}
	if err := validateHTTPSURL(manifestURL); err != nil {
		return result, fmt.Errorf("invalid manifest URL: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return result, err
	}
	requestClient := httpsClient(client)
	resp, err := requestClient.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.Request != nil {
		if err := validateHTTPSURL(resp.Request.URL.String()); err != nil {
			return result, fmt.Errorf("invalid manifest response URL: %w", err)
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result, fmt.Errorf("manifest request: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxManifestSize+1))
	if err != nil {
		return result, err
	}
	if len(data) > maxManifestSize {
		return result, errors.New("manifest exceeds 1 MiB")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&result.Manifest); err != nil {
		return result, fmt.Errorf("decode manifest: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return result, errors.New("manifest contains trailing data")
	}
	if _, err := parseVersion(result.Manifest.Version); err != nil {
		return Result{}, fmt.Errorf("invalid manifest version: %w", err)
	}
	cmp, _ := CompareVersions(result.Manifest.Version, currentVersion)
	result.Available = cmp > 0
	for _, asset := range result.Manifest.Assets {
		if len(asset.SHA256) != sha256.Size*2 {
			return Result{}, errors.New("asset has malformed SHA-256")
		}
		if _, err := hex.DecodeString(asset.SHA256); err != nil {
			return Result{}, errors.New("asset has malformed SHA-256")
		}
		if err := validateHTTPSURL(asset.URL); err != nil {
			return Result{}, fmt.Errorf("invalid asset URL: %w", err)
		}
		if asset.GOOS == goos && asset.GOARCH == goarch {
			if result.Asset.URL != "" {
				return Result{}, errors.New("manifest has duplicate platform assets")
			}
			result.Asset = asset
		}
	}
	if result.Asset.URL == "" {
		return Result{}, fmt.Errorf("no asset for %s/%s", goos, goarch)
	}
	return result, nil
}

func httpsClient(client *http.Client) *http.Client {
	secure := *client
	checkRedirect := client.CheckRedirect
	secure.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if err := validateHTTPSURL(req.URL.String()); err != nil {
			return fmt.Errorf("refusing insecure redirect: %w", err)
		}
		if checkRedirect != nil {
			return checkRedirect(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}
	return &secure
}

func validateHTTPSURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "https" || u.Host == "" {
		return errors.New("URL must use HTTPS and include a host")
	}
	if u.User != nil {
		return errors.New("URL must not contain credentials")
	}
	return nil
}

func Download(ctx context.Context, client *http.Client, asset Asset, dst string) error {
	if client == nil {
		return errors.New("HTTP client is required")
	}
	if err := validateHTTPSURL(asset.URL); err != nil {
		return fmt.Errorf("invalid asset URL: %w", err)
	}
	expected, err := decodeSHA256(asset.SHA256)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.URL, nil)
	if err != nil {
		return err
	}
	requestClient := httpsClient(client)
	resp, err := requestClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.Request != nil {
		if err := validateHTTPSURL(resp.Request.URL.String()); err != nil {
			return fmt.Errorf("invalid download response URL: %w", err)
		}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download request: %s", resp.Status)
	}
	if resp.ContentLength > maxUpdateArchiveSize {
		return errors.New("update archive exceeds 40 MiB")
	}
	return atomicWrite(dst, func(f *os.File) error {
		h := sha256.New()
		n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, maxUpdateArchiveSize+1))
		if err != nil {
			return err
		}
		if n > maxUpdateArchiveSize {
			return errors.New("update archive exceeds 40 MiB")
		}
		if !equalBytes(h.Sum(nil), expected) {
			return errors.New("download SHA-256 mismatch")
		}
		return nil
	})
}

func VerifyFile(path, expectedSHA256 string) error {
	expected, err := decodeSHA256(expectedSHA256)
	if err != nil {
		return err
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if !equalBytes(h.Sum(nil), expected) {
		return errors.New("file SHA-256 mismatch")
	}
	return nil
}

func decodeSHA256(s string) ([]byte, error) {
	if len(s) != sha256.Size*2 {
		return nil, errors.New("malformed SHA-256")
	}
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, errors.New("malformed SHA-256")
	}
	return b, nil
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}

func ExtractExecutable(zipPath, dst string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	var exe *zip.File
	for _, f := range zr.File {
		name := strings.ReplaceAll(f.Name, "\\", "/")
		if f.FileInfo().IsDir() {
			if name != "." && name != "./" {
				return fmt.Errorf("unexpected directory %q", f.Name)
			}
			continue
		}
		if name != "ahko.exe" || f.Mode()&os.ModeType != 0 && !f.Mode().IsRegular() {
			return fmt.Errorf("unexpected archive entry %q", f.Name)
		}
		if exe != nil {
			return errors.New("duplicate ahko.exe entry")
		}
		if f.UncompressedSize64 > maxExecutableSize {
			return errors.New("ahko.exe exceeds 32 MiB")
		}
		exe = f
	}
	if exe == nil {
		return errors.New("archive missing root ahko.exe")
	}
	return atomicWrite(dst, func(out *os.File) error {
		r, err := exe.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		n, err := io.Copy(out, io.LimitReader(r, maxExecutableSize+1))
		if err != nil {
			return err
		}
		if n > maxExecutableSize {
			return errors.New("ahko.exe exceeds 32 MiB")
		}
		if uint64(n) != exe.UncompressedSize64 {
			return errors.New("ahko.exe size mismatch")
		}
		return nil
	})
}

func atomicWrite(dst string, write func(*os.File) error) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".update-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err = write(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, dst)
}
