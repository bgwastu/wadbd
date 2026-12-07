package daemon

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFirstStartThisBoot(t *testing.T) {
	dir := t.TempDir()
	bootID := filepath.Join(dir, "boot_id")
	state := filepath.Join(dir, "state")
	check := func(id string, want bool) {
		t.Helper()
		if err := os.WriteFile(bootID, []byte(id), 0600); err != nil {
			t.Fatal(err)
		}
		if got := firstStartThisBoot(bootID, state); got != want {
			t.Fatalf("firstStartThisBoot with boot %q = %v, want %v", id, got, want)
		}
	}
	check("a\n", true)
	check("a\n", false)
	check("b\n", true)
}

func TestOpenLogRotates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wadbd.log")
	if err := os.WriteFile(path, make([]byte, maxLogSize+1), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := openLog(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || info.Size() != 0 {
		t.Fatalf("new log: info=%v err=%v, want empty file", info, err)
	}
	if info, err := os.Stat(path + ".old"); err != nil || info.Size() != maxLogSize+1 {
		t.Fatalf("rotated log missing or truncated: %v", err)
	}
}
