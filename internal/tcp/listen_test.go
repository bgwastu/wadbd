package tcp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListeningIn(t *testing.T) {
	const header = "  sl  local_address rem_address   st\n"
	dir := t.TempDir()
	write := func(name, body string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(header+body), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	// An established session on 5555 (15B3) is not a listener.
	v4 := write("tcp", "   0: 3201A8C0:15B3 3301A8C0:C350 01\n")
	v6 := write("tcp6", "   0: 00000000000000000000000000000000:15B3 00000000000000000000000000000000:0000 0A\n")

	for _, tc := range []struct {
		name    string
		port    int
		tables  []string
		want    bool
		wantErr bool
	}{
		{"ipv6 wildcard listener", 5555, []string{v4, v6}, true, false},
		{"established only", 5555, []string{v4}, false, false},
		{"other port", 5556, []string{v4, v6}, false, false},
		{"unreadable table is unknown", 5555, []string{v4, filepath.Join(dir, "missing")}, false, true},
		{"listener found despite unreadable table", 5555, []string{filepath.Join(dir, "missing"), v6}, true, false},
	} {
		got, err := listeningIn(tc.port, tc.tables...)
		if got != tc.want || (err != nil) != tc.wantErr {
			t.Errorf("%s: got (%v, %v), want (%v, error=%v)", tc.name, got, err, tc.want, tc.wantErr)
		}
	}
}
