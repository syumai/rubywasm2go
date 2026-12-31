package base

import (
	"errors"
	"io/fs"
	"os"
	"testing"
)

func TestMemHardLinks(t *testing.T) {
	m := NewMemFS()
	image := []byte("abc")
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(m.ShareFile("dir/x", image, 0644))
	check(m.Link("dir/x", "alias"))
	f, err := m.OpenFile("alias", os.O_RDWR, 0)
	check(err)
	defer f.Close()
	info, err := m.Stat("dir/x")
	check(err)
	inode := info.Sys().(*fileStat).ino
	count := func(want uint64) {
		t.Helper()
		fi, err := f.Stat()
		check(err)
		st := fi.Sys().(*fileStat)
		if st.ino != inode || st.nlink != want {
			t.Fatalf("inode %d links %d, want %d/%d", st.ino, st.nlink, inode, want)
		}
	}
	count(2)
	if !errors.Is(m.Link("dir/x", "alias"), fs.ErrExist) || !errors.Is(m.Link("dir", "bad"), fs.ErrPermission) {
		t.Fatal("invalid link accepted")
	}
	_, err = f.WriteAt([]byte("z"), 0)
	check(err)
	if string(image) != "abc" {
		t.Fatal("modified shared image")
	}
	check(m.Rename("dir/x", "alias"))
	original, err := m.OpenFile("dir/x", os.O_RDONLY, 0)
	check(err)
	defer original.Close()
	buf := make([]byte, 3)
	_, err = original.ReadAt(buf, 0)
	check(err)
	if string(buf) != "zbc" {
		t.Fatal(string(buf))
	}
	check(m.Unlink("dir/x"))
	count(1)
	check(m.WriteFile("new", nil, 0600))
	check(m.Rename("new", "alias"))
	count(0)
	_, err = f.ReadAt(buf, 0)
	check(err)
	if string(buf) != "zbc" {
		t.Fatal(string(buf))
	}
}
