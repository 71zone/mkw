package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// version is set at release time: -ldflags "-X main.version=1.2.3".
var version = "dev"

const (
	releaseRepo      = "71zone/mkw"
	maxDownload      = 200 << 20
	updateCheckEvery = 24 * time.Hour
)

type release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"url"` // API URL; works with or without a token
	} `json:"assets"`
}

func (r *release) asset(name string) (string, bool) {
	for _, a := range r.Assets {
		if a.Name == name {
			return a.URL, true
		}
	}
	return "", false
}

// updateAPI is the GitHub API root. MKW_UPDATE_API points it at a mirror or a test server.
func updateAPI() string {
	if u := os.Getenv("MKW_UPDATE_API"); u != "" {
		return strings.TrimRight(u, "/")
	}
	return "https://api.github.com"
}

// updateToken finds an optional token (it lifts the anonymous rate limit): GITHUB_TOKEN, GH_TOKEN, else the gh CLI.
func updateToken() string {
	for _, k := range []string{"GITHUB_TOKEN", "GH_TOKEN"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gh", "auth", "token").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func apiGet(client *http.Client, url, token, accept string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "mkw/"+version)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		hint := ""
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusUnauthorized {
			hint = " (rate limited? set GITHUB_TOKEN or run `gh auth login`)"
		}
		return nil, fmt.Errorf("GET %s: %s%s", url, resp.Status, hint)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxDownload {
		return nil, fmt.Errorf("GET %s: larger than %d MB", url, maxDownload>>20)
	}
	return b, nil
}

func latestRelease(client *http.Client, token string) (*release, error) {
	b, err := apiGet(client, updateAPI()+"/repos/"+releaseRepo+"/releases/latest", token, "application/vnd.github+json")
	if err != nil {
		return nil, err
	}
	var r release
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("bad release json: %w", err)
	}
	if r.Tag == "" {
		return nil, errors.New("latest release has no tag")
	}
	return &r, nil
}

func assetName(goos, goarch string) string {
	return fmt.Sprintf("mkw_%s_%s.tar.gz", goos, goarch)
}

// compareVersions compares dotted numeric versions ("v1.2.3" or "1.2.3"). A
// pre-release suffix is ignored. It returns -1, 0 or 1.
func compareVersions(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	for i := range 3 {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func versionParts(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	var out [3]int
	for i, s := range strings.SplitN(v, ".", 3) {
		out[i], _ = strconv.Atoi(s)
	}
	return out
}

// selfUpdate downloads the release asset for goos/goarch, checks it against
// checksums.txt, and atomically replaces the file at exe.
func selfUpdate(client *http.Client, rel *release, token, exe, goos, goarch string) error {
	name := assetName(goos, goarch)
	assetURL, ok := rel.asset(name)
	if !ok {
		return fmt.Errorf("release %s has no build for %s/%s (%s)", rel.Tag, goos, goarch, name)
	}
	sumsURL, ok := rel.asset("checksums.txt")
	if !ok {
		return fmt.Errorf("release %s has no checksums.txt", rel.Tag)
	}
	const octet = "application/octet-stream"
	sums, err := apiGet(client, sumsURL, token, octet)
	if err != nil {
		return err
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("checksums.txt has no entry for %s", name)
	}
	archive, err := apiGet(client, assetURL, token, octet)
	if err != nil {
		return err
	}
	if sum := sha256.Sum256(archive); hex.EncodeToString(sum[:]) != want {
		return fmt.Errorf("checksum mismatch for %s: refusing to install", name)
	}
	bin, err := extractBinary(archive)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(exe), ".mkw-update-*")
	if err != nil {
		return fmt.Errorf("cannot write next to %s: %w", exe, err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(bin); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), exe)
}

func extractBinary(archive []byte) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, errors.New("archive has no mkw binary")
		}
		if err != nil {
			return nil, err
		}
		if h.Typeflag == tar.TypeReg && path.Base(h.Name) == "mkw" {
			return io.ReadAll(io.LimitReader(tr, maxDownload))
		}
	}
}

func cmdUpdate(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(stdout)
	check := fs.Bool("check", false, "only report whether a newer release exists")
	force := fs.Bool("force", false, "replace a dev build")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	token := updateToken()
	rel, err := latestRelease(&http.Client{Timeout: 30 * time.Second}, token)
	if err != nil {
		return err
	}
	if version == "dev" && !*force {
		return fmt.Errorf("this is a dev build (built from source); latest release is %s. Use --force to replace it", rel.Tag)
	}
	if version != "dev" && compareVersions(version, rel.Tag) >= 0 {
		fmt.Fprintf(stdout, "mkw %s is up to date (latest %s)\n", version, rel.Tag)
		return nil
	}
	if *check {
		fmt.Fprintf(stdout, "mkw %s is available (you run %s): run `mkw update`\n", rel.Tag, version)
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	if err := selfUpdate(client, rel, token, exe, runtime.GOOS, runtime.GOARCH); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "updated %s: %s -> %s\n", exe, version, rel.Tag)
	return nil
}

// stateRoot is where mkw keeps its small cache. MKW_STATE_DIR overrides it.
func stateRoot() string {
	if d := os.Getenv("MKW_STATE_DIR"); d != "" {
		return d
	}
	if d := os.Getenv("XDG_STATE_HOME"); d != "" {
		return filepath.Join(d, "mkw")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".local", "state", "mkw")
}

type updateCache struct {
	Checked time.Time `json:"checked"`
	Latest  string    `json:"latest"`
}

// updateNotice returns a one-line notice when a newer release exists, or "".
// It asks GitHub at most once per day (1 s timeout; a failure counts as a
// check, so being offline never slows later commands). It installs nothing.
func updateNotice(now time.Time) string {
	if version == "dev" || os.Getenv("MKW_NO_UPDATE_CHECK") != "" {
		return ""
	}
	file := filepath.Join(stateRoot(), "update-check.json")
	var cache updateCache
	if b, err := os.ReadFile(file); err == nil {
		json.Unmarshal(b, &cache)
	}
	if now.Sub(cache.Checked) >= updateCheckEvery {
		cache.Checked = now
		if rel, err := latestRelease(&http.Client{Timeout: time.Second}, updateToken()); err == nil {
			cache.Latest = rel.Tag
		}
		if b, err := json.Marshal(cache); err == nil {
			os.MkdirAll(filepath.Dir(file), 0o755)
			os.WriteFile(file, b, 0o644)
		}
	}
	if cache.Latest != "" && compareVersions(version, cache.Latest) < 0 {
		return fmt.Sprintf("mkw %s is available (you run %s): run `mkw update`", cache.Latest, version)
	}
	return ""
}
