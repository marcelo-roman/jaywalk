package edition

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	className = "Windows.ApplicationModel.StartupTask"
	patience  = 5 * time.Second

	multiThreaded = 1

	queryInterface = 0
	release        = 2
	getTask        = 7
	requestEnable  = 6
	disable        = 7
	readState      = 8
	readStatus     = 7
	getResults     = 8

	running   = 0
	completed = 1

	enabled         = 2
	enabledByPolicy = 4
)

var (
	idStatics   = windows.GUID{Data1: 0xEE5B60BD, Data2: 0xA148, Data3: 0x41A7, Data4: [8]byte{0xB2, 0x6E, 0xE8, 0xB8, 0x8A, 0x1E, 0x62, 0xF8}}
	idAsyncInfo = windows.GUID{Data1: 0x36, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}

	combase               = windows.NewLazySystemDLL("combase.dll")
	procRoInitialize      = combase.NewProc("RoInitialize")
	procRoUninitialize    = combase.NewProc("RoUninitialize")
	procActivationFactory = combase.NewProc("RoGetActivationFactory")
	procCreateString      = combase.NewProc("WindowsCreateString")
	procDeleteString      = combase.NewProc("WindowsDeleteString")
)

func Starts() (bool, error) { return withTask(func(uintptr) error { return nil }) }

func Start(on bool) (bool, error) {
	return withTask(func(task uintptr) error {
		if !on {
			return call(task, disable)
		}
		var operation uintptr
		if err := call(task, requestEnable, uintptr(unsafe.Pointer(&operation))); err != nil {
			return err
		}
		var state int32
		return finish(operation, uintptr(unsafe.Pointer(&state)))
	})
}

func withTask(change func(task uintptr) error) (on bool, err error) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if r, _, _ := procRoInitialize.Call(multiThreaded); int32(r) >= 0 {
			defer procRoUninitialize.Call()
		}
		var task uintptr
		if task, err = openTask(); err != nil {
			return
		}
		defer call(task, release)
		if err = change(task); err != nil {
			return
		}
		var state int32
		err = call(task, readState, uintptr(unsafe.Pointer(&state)))
		on = state == enabled || state == enabledByPolicy
	}()
	<-done
	return on, err
}

func openTask() (uintptr, error) {
	class, err := newString(className)
	if err != nil {
		return 0, err
	}
	defer procDeleteString.Call(class)
	id, err := newString(TaskID)
	if err != nil {
		return 0, err
	}
	defer procDeleteString.Call(id)

	var statics, operation, task uintptr
	if r, _, _ := procActivationFactory.Call(class, uintptr(unsafe.Pointer(&idStatics)), uintptr(unsafe.Pointer(&statics))); int32(r) < 0 {
		return 0, failure(r)
	}
	defer call(statics, release)
	if err := call(statics, getTask, id, uintptr(unsafe.Pointer(&operation))); err != nil {
		return 0, err
	}
	err = finish(operation, uintptr(unsafe.Pointer(&task)))
	return task, err
}

//go:uintptrescapes
func finish(operation, result uintptr) error {
	defer call(operation, release)
	var info uintptr
	if err := call(operation, queryInterface, uintptr(unsafe.Pointer(&idAsyncInfo)), uintptr(unsafe.Pointer(&info))); err != nil {
		return err
	}
	defer call(info, release)
	status := int32(running)
	for limit := time.Now().Add(patience); ; time.Sleep(time.Millisecond) {
		if err := call(info, readStatus, uintptr(unsafe.Pointer(&status))); err != nil {
			return err
		}
		if status != running {
			break
		}
		if time.Now().After(limit) {
			return errors.New("no answer from Windows")
		}
	}
	if err := call(operation, getResults, result); err != nil {
		return err
	}
	if status != completed {
		return errors.New("the request was cancelled by Windows")
	}
	return nil
}

func newString(text string) (uintptr, error) {
	wide, err := windows.UTF16FromString(text)
	if err != nil {
		return 0, err
	}
	var handle uintptr
	if r, _, _ := procCreateString.Call(uintptr(unsafe.Pointer(&wide[0])), uintptr(len(wide)-1), uintptr(unsafe.Pointer(&handle))); int32(r) < 0 {
		return 0, failure(r)
	}
	return handle, nil
}

//go:uintptrescapes
func call(object uintptr, position uintptr, args ...uintptr) error {
	table := *(*uintptr)(unsafe.Pointer(object))
	function := *(*uintptr)(unsafe.Pointer(table + position*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(function, append([]uintptr{object}, args...)...)
	if position != release && int32(r) < 0 {
		return failure(r)
	}
	return nil
}

func failure(code uintptr) error { return fmt.Errorf("error 0x%08X from Windows", uint32(code)) }
