package assist

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	folder       = `\\.\pipe\jaywalk-input-`
	joinWithin   = 10 * time.Second
	pipeBuffer   = 64 << 10
	program      = "jaywalk.exe"
	Program      = "jaywalk-input.exe"
	highestLevel = 0x3000
)

var (
	kernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procClientProcess = kernel32.NewProc("GetNamedPipeClientProcessId")
	procServerProcess = kernel32.NewProc("GetNamedPipeServerProcessId")

	ErrRefused = errors.New("the request for an administrator was refused")
)

func Installed() string {
	root, err := windows.KnownFolderPath(windows.FOLDERID_ProgramFiles, 0)
	if err != nil {
		return ""
	}
	return existing(filepath.Join(root, "Jaywalk", Program))
}

func Beside() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return existing(filepath.Join(filepath.Dir(exe), Program))
}

func existing(path string) string {
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

func Start(path string, asAdministrator bool) (*Link, error) {
	name := folder + rand.Text()
	pipe, err := listenAt(name)
	if err != nil {
		return nil, err
	}
	verb := "open"
	if asAdministrator {
		verb = "runas"
	}
	err = windows.ShellExecute(0, windows.StringToUTF16Ptr(verb), windows.StringToUTF16Ptr(path), windows.StringToUTF16Ptr(name), nil, windows.SW_HIDE)
	if err == nil {
		err = accept(pipe)
	}
	if err == nil {
		err = expect(procClientProcess, pipe, func(peer string) error {
			if !strings.EqualFold(peer, path) {
				return fmt.Errorf("assist: %s is not the helper", peer)
			}
			return nil
		})
	}
	if err != nil {
		windows.CloseHandle(pipe)
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return nil, ErrRefused
		}
		return nil, err
	}
	return Join(os.NewFile(uintptr(pipe), name))
}

func Dial(name string) (*os.File, error) {
	if !strings.HasPrefix(name, folder) {
		return nil, errors.New("assist: Jaywalk opens this program")
	}
	pipe, err := windows.CreateFile(windows.StringToUTF16Ptr(name), windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED|windows.SECURITY_SQOS_PRESENT|windows.SECURITY_IDENTIFICATION, 0)
	if err != nil {
		return nil, err
	}
	if err := expect(procServerProcess, pipe, trusted); err != nil {
		windows.CloseHandle(pipe)
		return nil, err
	}
	return os.NewFile(uintptr(pipe), name), nil
}

func listenAt(name string) (windows.Handle, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return 0, err
	}
	access, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;BA)(A;;GA;;;" + user.User.Sid.String() + ")")
	if err != nil {
		return 0, err
	}
	rules := windows.SecurityAttributes{SecurityDescriptor: access}
	rules.Length = uint32(unsafe.Sizeof(rules))
	return windows.CreateNamedPipe(windows.StringToUTF16Ptr(name),
		windows.PIPE_ACCESS_DUPLEX|windows.FILE_FLAG_OVERLAPPED|windows.FILE_FLAG_FIRST_PIPE_INSTANCE,
		windows.PIPE_TYPE_BYTE|windows.PIPE_REJECT_REMOTE_CLIENTS, 1, pipeBuffer, pipeBuffer, 0, &rules)
}

func accept(pipe windows.Handle) error {
	event, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(event)
	waiting := &windows.Overlapped{HEvent: event}
	switch err := windows.ConnectNamedPipe(pipe, waiting); err {
	case nil, windows.ERROR_PIPE_CONNECTED:
		return nil
	case windows.ERROR_IO_PENDING:
	default:
		return err
	}
	var n uint32
	if r, _ := windows.WaitForSingleObject(event, uint32(joinWithin.Milliseconds())); r != windows.WAIT_OBJECT_0 {
		windows.CancelIoEx(pipe, waiting)
		windows.GetOverlappedResult(pipe, waiting, &n, true)
		return errors.New("the helper for windows of an administrator did not answer")
	}
	return windows.GetOverlappedResult(pipe, waiting, &n, false)
}

func expect(which *windows.LazyProc, pipe windows.Handle, check func(peer string) error) error {
	var id uint32
	if r, _, err := which.Call(uintptr(pipe), uintptr(unsafe.Pointer(&id))); r == 0 {
		return err
	}
	peer, err := pathOf(id)
	if err != nil {
		return err
	}
	return check(peer)
}

func trusted(peer string) error {
	if !strings.EqualFold(filepath.Base(peer), program) {
		return fmt.Errorf("assist: %s is not Jaywalk", peer)
	}
	if !hasUIAccess(windows.GetCurrentProcessToken()) {
		return nil
	}
	own, err := os.Executable()
	if err != nil {
		return err
	}
	mine, err := signerOf(own)
	if err != nil {
		return err
	}
	theirs, err := signerOf(peer)
	if err != nil {
		return err
	}
	if mine != theirs {
		return fmt.Errorf("assist: %s is signed by %s", peer, theirs)
	}
	return nil
}
