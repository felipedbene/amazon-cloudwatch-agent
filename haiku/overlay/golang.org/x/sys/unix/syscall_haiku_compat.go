// Copyright 2026 The DeBeOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build haiku

// Haiku support for golang.org/x/sys/unix, as much as amazon-cloudwatch-agent
// needs (felipedbene/Haiku-Graviton#1205). Upstream x/sys has no haiku port,
// so on GOOS=haiku the package is empty and every caller fails to compile.
//
// Most of this re-exports what the haiku/arm64 standard library already has
// (korli/go plus Haiku-Graviton's patches): the constants, Mmap/Munmap, Flock,
// SetsockoptInt. The calls syscall lacks (madvise, msync, mlock, munlock,
// isatty) go straight to libroot through syscall's sysvicall6, the same way
// x/sys does it on Solaris.

package unix

import (
	"syscall"
	"unsafe"
)

type Errno = syscall.Errno

const (
	EAGAIN      = syscall.EAGAIN
	EBADF       = syscall.EBADF
	EINTR       = syscall.EINTR
	EINVAL      = syscall.EINVAL
	ENOENT      = syscall.ENOENT
	ENOSYS      = syscall.ENOSYS
	EPERM       = syscall.EPERM
	EWOULDBLOCK = syscall.EWOULDBLOCK

	LOCK_SH = syscall.LOCK_SH
	LOCK_EX = syscall.LOCK_EX
	LOCK_NB = syscall.LOCK_NB
	LOCK_UN = syscall.LOCK_UN

	PROT_NONE  = syscall.PROT_NONE
	PROT_READ  = syscall.PROT_READ
	PROT_WRITE = syscall.PROT_WRITE
	PROT_EXEC  = syscall.PROT_EXEC

	MAP_SHARED    = syscall.MAP_SHARED
	MAP_PRIVATE   = syscall.MAP_PRIVATE
	MAP_ANON      = syscall.MAP_ANON
	MAP_ANONYMOUS = syscall.MAP_ANONYMOUS

	MS_ASYNC      = 0x1 // <sys/mman.h>
	MS_SYNC       = 0x2
	MS_INVALIDATE = 0x4

	MADV_NORMAL     = 0x1 // <sys/mman.h>
	MADV_SEQUENTIAL = 0x2
	MADV_RANDOM     = 0x3
	MADV_WILLNEED   = 0x4
	MADV_DONTNEED   = 0x5
	MADV_FREE       = 0x6

	SOL_SOCKET   = syscall.SOL_SOCKET
	SO_KEEPALIVE = syscall.SO_KEEPALIVE
	SO_REUSEADDR = syscall.SO_REUSEADDR
	IPPROTO_TCP  = syscall.IPPROTO_TCP
	TCP_NODELAY  = syscall.TCP_NODELAY
)

func Mmap(fd int, offset int64, length int, prot int, flags int) ([]byte, error) {
	return syscall.Mmap(fd, offset, length, prot, flags)
}

func Munmap(b []byte) error { return syscall.Munmap(b) }

func Flock(fd int, how int) error { return syscall.Flock(fd, how) }

func SetsockoptInt(fd, level, opt int, value int) error {
	return syscall.SetsockoptInt(fd, level, opt, value)
}

func GetsockoptInt(fd, level, opt int) (int, error) {
	return syscall.GetsockoptInt(fd, level, opt)
}

// Implemented in asm_haiku_arm64.s (a jump to syscall.sysvicall6).
func sysvicall6(trap, nargs, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno)

//go:cgo_import_dynamic libc_madvise madvise "libroot.so"
//go:cgo_import_dynamic libc_msync msync "libroot.so"
//go:cgo_import_dynamic libc_mlock mlock "libroot.so"
//go:cgo_import_dynamic libc_munlock munlock "libroot.so"
//go:cgo_import_dynamic libc_isatty isatty "libroot.so"

//go:linkname procMadvise libc_madvise
//go:linkname procMsync libc_msync
//go:linkname procMlock libc_mlock
//go:linkname procMunlock libc_munlock
//go:linkname procIsatty libc_isatty

var (
	procMadvise,
	procMsync,
	procMlock,
	procMunlock,
	procIsatty libcFunc
)

type libcFunc uintptr

func bufCall(fn *libcFunc, b []byte, arg uintptr, nargs uintptr) error {
	var p unsafe.Pointer
	if len(b) > 0 {
		p = unsafe.Pointer(&b[0])
	}
	_, _, e := sysvicall6(uintptr(unsafe.Pointer(fn)), nargs, uintptr(p), uintptr(len(b)), arg, 0, 0, 0)
	if e != 0 {
		return e
	}
	return nil
}

func Madvise(b []byte, advice int) error { return bufCall(&procMadvise, b, uintptr(advice), 3) }

func Msync(b []byte, flags int) error { return bufCall(&procMsync, b, uintptr(flags), 3) }

func Mlock(b []byte) error { return bufCall(&procMlock, b, 0, 2) }

func Munlock(b []byte) error { return bufCall(&procMunlock, b, 0, 2) }

// Isatty reports whether fd is a terminal, from libroot's isatty(3). It is
// a Haiku-only addition: x/sys has no termios ioctls for haiku, so
// go-isatty's haiku file uses this instead of IoctlGetTermios.
func Isatty(fd int) bool {
	r, _, _ := sysvicall6(uintptr(unsafe.Pointer(&procIsatty)), 1, uintptr(fd), 0, 0, 0, 0, 0)
	return r == 1
}
