package menu

import "syscall"

func callOne(proc, value uintptr) { syscall.SyscallN(proc, value) }
