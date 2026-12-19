package service

import (
	"bufio"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/YuanZhe-99/MyGo-Helper/bundlesig"
	"github.com/YuanZhe-99/MyGo-Helper/fsutil"
	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

// TestInstalledProcess holds the installed executable open across a signed replacement.
func TestInstalledProcess(t *testing.T) {
	if os.Getenv("MYGO_TEST_INSTALLED_PROCESS") != "1" {
		t.Skip("child of the signed update test")
	}
	fmt.Println("ready")
	if _, err := io.Copy(io.Discard, os.Stdin); err != nil {
		t.Fatal(err)
	}
}

// TestSignedServiceLifecycle uses fresh application keys, an actual process and a private install root.
// Inputs: MYGO_TEST_PROTECTED_ROOT enables the privileged-path checks in an isolated test filesystem.
func TestSignedServiceLifecycle(t *testing.T) {
	protected := os.Getenv("MYGO_TEST_PROTECTED_ROOT")
	root := t.TempDir()
	if protected != "" {
		if err := fsutil.VerifyAdminOnlyPath(protected, true); err != nil {
			t.Fatal(err)
		}
		dir, err := os.MkdirTemp(protected, "service-")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.RemoveAll(dir); err != nil {
				t.Error(err)
			}
		})
		root = dir
	}
	// On macOS temporary directories may begin with an OS symlink.
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	name := "test-service"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pq, sk, err := mldsa65.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	allowed := []string{name, "build"}
	s := Spec{Name: "unit-test", Executable: name, BinDir: filepath.Join(root, "bin"), StateDir: filepath.Join(root, "state"), Required: allowed, RequireSigned: true, Verifier: bundlesig.Verifier{AllowedFiles: allowed, Key: pub, PQ: pq}}
	m := Manager{Spec: s}
	src := filepath.Join(root, "app")
	for _, dir := range []string{src, s.BinDir, s.StateDir} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(src, name), image, 0700); err != nil {
		t.Fatal(err)
	}
	sign := func(v string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(src, "build"), []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
		if err := bundlesig.Sign(src, v, allowed, key, sk); err != nil {
			t.Fatal(err)
		}
	}
	sign("1.0.0")
	register := func(dir string, b bundlesig.Bundle) error {
		if err := m.Uninstall(true, func(bool) error { t.Fatal("concurrent removal"); return nil }); !errors.Is(err, ErrBusy) {
			t.Fatal(err)
		}
		if err := s.Replace(b, nil); err != nil {
			return err
		}
		return fsutil.WriteJSON(filepath.Join(s.StateDir, "helper.json"), map[string]string{"app_dir": dir})
	}
	if err := m.Install(src, false, register); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReadSource(root, false); err == nil {
		t.Fatal("accepted a different path")
	}
	check := func(v string) {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(s.BinDir, "build"))
		if err != nil || string(b) != v {
			t.Fatalf("unexpected installed build, want %s: %v", v, err)
		}
	}
	check("1.0.0")
	if protected == "" {
		return
	}
	cmd := exec.CommandContext(t.Context(), s.Path(), "-test.run=^TestInstalledProcess$")
	cmd.Env = append(os.Environ(), "MYGO_TEST_INSTALLED_PROCESS=1")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		in.Close()
		if err := cmd.Wait(); err != nil {
			t.Error(err)
		}
	}()
	if line, err := bufio.NewReader(out).ReadString('\n'); err != nil || line != "ready\n" {
		t.Fatal("child unavailable", err)
	}
	update := func(path string, prepare func(string) error) error {
		return m.SelfUpdate(path, "1.0.0", false, nil, prepare)
	}
	if update(src, nil) == nil {
		t.Fatal("accepted replay")
	}
	sign("1.1.0")
	if update(root, nil) == nil {
		t.Fatal("accepted another source")
	}
	if err := update(src, func(string) error { return os.ErrPermission }); !errors.Is(err, os.ErrPermission) {
		t.Fatal(err)
	}
	check("1.0.0")
	if err := update(src, nil); err != nil {
		t.Fatal(err)
	}
	check("1.1.0")
	if err := update(src, nil); !errors.Is(err, ErrBusy) {
		t.Fatalf("restart pending: %v", err)
	}
	m.RestartFailed()
	if err := m.SelfUpdate(src, "1.1.0", false, nil, nil); err == nil || errors.Is(err, ErrBusy) {
		t.Fatalf("retry after restart failure: %v", err)
	}
}
