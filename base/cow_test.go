package base

import (
	"io"
	"os"
	"testing"
)

func TestShareFile(t *testing.T) {
	b := []byte("abcd")
	a, c := NewMemFS(), NewMemFS()
	for _, m := range []*MemFS{a, c} {
		if err := m.ShareFile("x", b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	f, e := a.OpenFile("x", os.O_RDWR, 0)
	if e != nil {
		t.Fatal(e)
	}
	if e = f.Truncate(1); e != nil {
		t.Fatal(e)
	}
	if e = f.Truncate(3); e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt([]byte("z"), 0); e != nil {
		t.Fatal(e)
	}
	buf := make([]byte, 3)
	if _, e = f.ReadAt(buf, 0); e != nil || string(buf) != "z\x00\x00" {
		t.Fatal(e, buf)
	}
	f.Close()
	if e = a.Unlink("x"); e != nil {
		t.Fatal(e)
	}
	if e = a.ShareFile("x", b, 0644); e != nil {
		t.Fatal(e)
	}
	f, e = a.OpenFile("x", os.O_WRONLY|os.O_TRUNC, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write([]byte("new")); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if e = a.ShareFile("x", b, 0644); e != nil {
		t.Fatal(e)
	}
	f, e = a.OpenFile("x", os.O_RDWR, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt([]byte("z"), 1); e != nil {
		t.Fatal(e)
	}
	f.Close()
	g, e := c.OpenFile("x", os.O_RDONLY, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	data, e := io.ReadAll(g)
	if e != nil || string(data) != "abcd" || string(b) != "abcd" {
		t.Fatal(e, data, b)
	}
}
