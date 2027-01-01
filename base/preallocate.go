package base

import "syscall"

// PreallocateMemFile reserves additional contiguous bytes after the current
// backing store without changing EOF, timestamps or the shared file offset.
// Only descriptors owned by mem are eligible, never mounts or transport files.
func (w *WasiStubs) PreallocateMemFile(mem *MemFS, fd int32, length int64) error {
	if length <= 0 {
		return syscall.EINVAL
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	op := w.fdsLocked()[fd]
	if op == nil || op.noWrite {
		return syscall.EBADF
	}
	f, ok := op.f.(*memFile)
	if !ok || mem == nil || f.fsys != mem {
		return syscall.ENOTSUP
	}
	mem.mu.Lock()
	defer mem.mu.Unlock()
	if err := f.validateOffset("preallocate", 0); err != nil {
		return err
	}
	node := f.node
	allocated := cap(node.data)
	if node.shared {
		// The unused suffix of an image slice may contain unrelated files.
		allocated = len(node.data)
	}
	// Limit explicit reservations to 64 MiB per backing store. Check before
	// adding an untrusted signed length or converting it to a host int.
	limit := min(mem.maxFileSize, int64(64<<20))
	if length > limit-int64(allocated) {
		return syscall.EFBIG
	}
	data := make([]byte, len(node.data), allocated+int(length))
	copy(data, node.data)
	node.data, node.shared = data, false
	return nil
}
