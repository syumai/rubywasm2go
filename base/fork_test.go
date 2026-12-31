package base

import (
	"io"
	"os"
	"testing"
)

func TestNewMemChild(t *testing.T) {
	mem, transport := NewMemFS(), NewMemFS()
	parent := NewWASI(WASIConfig{FS: mem})
	defer parent.CloseAll()
	for fd, fsys := range map[int32]*MemFS{8: mem, 9: transport} {
		f, err := fsys.OpenFile("pipe", os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			t.Fatal(err)
		}
		parent.setSlotLocked(fd, &wasiOpen{f: f})
	}
	child := parent.NewMemChild(WASIConfig{FS: mem}, mem)
	defer child.CloseAll()
	p, c := parent.fdsLocked(), child.fdsLocked()
	if c[8] == nil || c[8] != p[8] || c[9] != nil || c[1] == p[1] {
		t.Fatal("invalid descriptor inheritance")
	}
	if _, err := c[8].f.Write([]byte("child")); err != nil {
		t.Fatal(err)
	}
	child.CloseAll()
	if _, err := p[8].f.Write([]byte(" parent")); err != nil {
		t.Fatal(err)
	}
	f, err := mem.OpenFile("pipe", os.O_RDONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil || string(data) != "child parent" {
		t.Fatalf("%q %v", data, err)
	}
}
