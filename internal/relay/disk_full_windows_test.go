//go:build integration

package relay

import (
	"syscall"
	"testing"
	"unsafe"
)

// fullDisk makes every further write to the open file at path fail until free, by locking its whole range from another handle.
func fullDisk(t *testing.T, path string) (free func()) {
	t.Helper()
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	const exclusiveNow = 3 // LOCKFILE_EXCLUSIVE_LOCK | LOCKFILE_FAIL_IMMEDIATELY
	all := uintptr(^uint32(0))
	ok, _, err := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx").Call(uintptr(h), exclusiveNow, 0, all, all, uintptr(unsafe.Pointer(new(syscall.Overlapped))))
	if ok == 0 {
		t.Fatal(err)
	}
	return func() { _ = syscall.CloseHandle(h) }
}
