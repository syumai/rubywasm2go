package base

import (
	"errors"
	"io"
	"os"
	"syscall"
	"testing"
)

func TestPreallocateMemFile(t *testing.T) {
	mem := NewMemFS()
	w := NewWASI(WASIConfig{FS: mem})
	defer w.CloseAll()
	image := []byte("abcSECRET")
	if err := mem.ShareFile("file", image[:3], 0600); err != nil {
		t.Fatal(err)
	}
	file, err := mem.OpenFile("file", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	f := file.(*memFile)
	w.setSlotLocked(8, &wasiOpen{f: f})
	if _, err = f.Seek(2, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	before := f.node.modTime
	for _, n := range []int64{4096, 1024} {
		if err = w.PreallocateMemFile(mem, 8, n); err != nil {
			t.Fatal(err)
		}
	}
	if cap(f.node.data) != 3+4096+1024 || string(f.node.data) != "abc" || f.off != 2 || f.node.modTime != before || f.node.shared {
		t.Fatalf("invalid reservation: %d/%d off=%d", len(f.node.data), cap(f.node.data), f.off)
	}
	backing := &f.node.data[0]
	if _, err = f.WriteAt([]byte("x"), 4096); err != nil {
		t.Fatal(err)
	}
	if backing != &f.node.data[0] || string(image) != "abcSECRET" || string(f.node.data[3:9]) != "\x00\x00\x00\x00\x00\x00" {
		t.Fatal("reserved capacity not reused or image leaked")
	}
	for _, tc := range []struct {
		fs   *MemFS
		fd   int32
		size int64
		want error
	}{
		{mem, 8, 0, syscall.EINVAL}, {mem, 8, 1<<63 - 1, syscall.EFBIG}, {mem, 8, 64 << 20, syscall.EFBIG}, {mem, 9, 1, syscall.EBADF}, {NewMemFS(), 8, 1, syscall.ENOTSUP},
	} {
		if err := w.PreallocateMemFile(tc.fs, tc.fd, tc.size); !errors.Is(err, tc.want) {
			t.Fatalf("got %v want %v", err, tc.want)
		}
	}
	if &f.node.data[0] != backing {
		t.Fatal("failed reservation changed capacity")
	}
}
