package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// program is a stand-in for a harmattan program that says its version and passes or fails its own cases.
func program(version string, works bool) string {
	code := 0
	if !works {
		code = 1
	}
	return fmt.Sprintf("#!/bin/sh\ncase $1 in version) echo 'harmattan %s, rules x' ;; try) exit %d ;; rules) echo 'rules of %s' ;; esac\n", version, code, version)
}

func releaseOf(t *testing.T, version, text string) map[string][]byte {
	t.Helper()
	var raw bytes.Buffer
	z := gzip.NewWriter(&raw)
	w := tar.NewWriter(z)
	if err := w.WriteHeader(&tar.Header{Name: "harmattan", Mode: 0o755, Size: int64(len(text))}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(text)); err != nil || w.Close() != nil || z.Close() != nil {
		t.Fatal("cannot make the archive")
	}
	name := "harmattan_" + version + "_linux_amd64.tar.gz"
	return map[string][]byte{name: raw.Bytes(), "SHA256SUMS": fmt.Appendf(nil, "%x  %s\n", sha256.Sum256(raw.Bytes()), name)}
}

func updating(t *testing.T, version string, files map[string][]byte) (Copy, *bytes.Buffer) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in program is a shell script")
	}
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if b, ok := files[filepath.Base(r.URL.Path)]; ok {
			_, _ = w.Write(b)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(web.Close)
	exe := filepath.Join(t.TempDir(), "harmattan")
	if err := os.WriteFile(exe, []byte(program(version, true)), 0o755); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	return Copy{Exe: exe, Version: version, System: "linux", CPU: "amd64", Releases: web.URL, Out: &out}, &out
}

func has(t *testing.T, u Copy, version string) {
	t.Helper()
	b, err := os.ReadFile(u.Exe)
	if err != nil || string(b) != program(version, true) {
		t.Errorf("the program in place is not %s: %v", version, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(u.Exe), ".harmattan-*")); len(left) > 0 {
		t.Error("left behind", left)
	}
}

func TestUpdateAndBack(t *testing.T) {
	u, out := updating(t, "0.1.0", releaseOf(t, "0.2.0", program("0.2.0", true)))
	if next, err := u.Newer(); err != nil || next != "0.2.0" {
		t.Error("the check did not find the newer version:", next, err)
	}
	has(t, u, "0.1.0")
	if err := u.Update(); err != nil {
		t.Fatal(err)
	}
	has(t, u, "0.2.0")
	if !strings.Contains(out.String(), "rules of 0.2.0") || !strings.Contains(out.String(), "update --back") {
		t.Error("it did not say what changed or how to go back:", out)
	}
	if err := u.Back(); err != nil {
		t.Fatal(err)
	}
	has(t, u, "0.1.0")
}

func TestUpdateFromAFolder(t *testing.T) {
	files := releaseOf(t, "0.2.0", program("0.2.0", true))
	u, _ := updating(t, "0.1.0", nil)
	u.From = t.TempDir()
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(u.From, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := u.Update(); err != nil {
		t.Fatal(err)
	}
	has(t, u, "0.2.0")
}

// Whatever goes wrong, the copy that works stays.
func TestUpdateKeepsAWorkingCopy(t *testing.T) {
	good := releaseOf(t, "0.2.0", program("0.2.0", true))
	damaged := map[string][]byte{"SHA256SUMS": good["SHA256SUMS"], "harmattan_0.2.0_linux_amd64.tar.gz": []byte("changed")}
	for name, c := range map[string]struct {
		files map[string][]byte
		say   string
	}{
		"damaged":           {damaged, "damaged"},
		"older":             {releaseOf(t, "0.0.9", program("0.0.9", true)), "newer"},
		"fails its cases":   {releaseOf(t, "0.2.0", program("0.2.0", false)), "built-in cases"},
		"is another":        {releaseOf(t, "0.2.0", program("0.3.0", true)), "0.2.0"},
		"nothing published": {nil, "Cannot get"},
	} {
		u, out := updating(t, "0.1.0", c.files)
		err := u.Update()
		if said := fmt.Sprint(err, out); !strings.Contains(strings.ToLower(said), strings.ToLower(c.say)) {
			t.Errorf("%s: it said %s", name, said)
		}
		has(t, u, "0.1.0")
	}
}

func TestUpdateLeavesOtherOwnersAlone(t *testing.T) {
	for _, c := range []struct{ exe, version, say string }{
		{"/harmattan", "0.1.0", "image"},
		{"/opt/homebrew/Cellar/harmattan/0.1.0/bin/harmattan", "0.1.0", "package manager"},
		{"/usr/bin/harmattan", "0.1.0", "package manager"},
		{"/home/a/harmattan", "0.1.0-dev", "source"},
	} {
		if err := (Copy{Exe: c.exe, Version: c.version, System: "linux"}).owned(); err == nil || !strings.Contains(err.Error(), c.say) {
			t.Error(c.exe, err)
		}
	}
	if err := (Copy{Exe: "/usr/local/bin/harmattan", Version: "0.1.0", System: "linux"}).owned(); err != nil {
		t.Error(err)
	}
}

func TestUpdateRefusesAPlainAddress(t *testing.T) {
	u := Copy{Version: "0.1.0", System: "linux", CPU: "amd64", Releases: "http://example.org"}
	if _, _, _, err := u.newest(); err == nil || !strings.Contains(err.Error(), "https") {
		t.Error(err)
	}
}

func TestVersionOrder(t *testing.T) {
	order := []string{"0.1.0-dev", "0.1.0-rc.1", "0.1.0", "0.1.1", "0.2.0", "0.10.0", "1.0.0-rc.1", "1.0.0"}
	for i := range order {
		for j := range order {
			if got := newer(order[i], order[j]); got != (i > j) {
				t.Errorf("newer(%s, %s) is %v", order[i], order[j], got)
			}
		}
	}
}
