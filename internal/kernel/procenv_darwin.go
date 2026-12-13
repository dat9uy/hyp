package kernel

import (
	"bytes"
	"encoding/binary"
	"syscall"
	"unsafe"
)

// envOf gives the settings of process pid, read with sysctl
// KERN_PROCARGS2, and whether hyp can read them. macOS gives the settings of
// a process of the same user that is not a program of the system; for
// another, it gives none.
func envOf(pid int) ([]string, bool) {
	mib := []int32{1, 49, int32(pid)} // CTL_KERN, KERN_PROCARGS2
	n := uintptr(0)
	if _, _, e := syscall.Syscall6(syscall.SYS___SYSCTL, uintptr(unsafe.Pointer(&mib[0])), 3, 0, uintptr(unsafe.Pointer(&n)), 0, 0); e != 0 || n < 4 {
		return nil, false
	}
	b := make([]byte, n)
	if _, _, e := syscall.Syscall6(syscall.SYS___SYSCTL, uintptr(unsafe.Pointer(&mib[0])), 3, uintptr(unsafe.Pointer(&b[0])), uintptr(unsafe.Pointer(&n)), 0, 0); e != 0 || n < 4 {
		return nil, false
	}
	return procArgsEnv(b[:n])
}

// procArgsEnv reads the settings from the bytes of KERN_PROCARGS2: the
// count of the words, the path of the program and its padding, the words,
// then each setting up to the first empty one.
func procArgsEnv(b []byte) ([]string, bool) {
	argc := int(binary.LittleEndian.Uint32(b))
	fields := bytes.Split(b[4:], []byte{0})
	i := 1 // after the path of the program
	for i < len(fields) && len(fields[i]) == 0 {
		i++
	}
	i += argc
	if i > len(fields) {
		return nil, false
	}
	var env []string
	for ; i < len(fields) && len(fields[i]) > 0; i++ {
		if bytes.IndexByte(fields[i], '=') > 0 {
			env = append(env, string(fields[i]))
		}
	}
	return env, len(env) > 0
}
