package assist

import (
	"errors"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	wintrust       = windows.NewLazySystemDLL("wintrust.dll")
	procProvider   = wintrust.NewProc("WTHelperProvDataFromStateData")
	procSigner     = wintrust.NewProc("WTHelperGetProvSignerFromChain")
	procSignerCert = wintrust.NewProc("WTHelperGetProvCertFromChain")
)

type providerCert struct {
	_    uint32
	cert *windows.CertContext
}

func signerOf(path string) (string, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	file := windows.WinTrustFileInfo{FilePath: name}
	file.Size = uint32(unsafe.Sizeof(file))
	data := windows.WinTrustData{
		UIChoice: windows.WTD_UI_NONE, RevocationChecks: windows.WTD_REVOKE_NONE, UnionChoice: windows.WTD_CHOICE_FILE,
		StateAction: windows.WTD_STATEACTION_VERIFY, FileOrCatalogOrBlobOrSgnrOrCert: unsafe.Pointer(&file),
		ProvFlags: windows.WTD_CACHE_ONLY_URL_RETRIEVAL,
	}
	data.Size = uint32(unsafe.Sizeof(data))
	err = windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	defer func() {
		data.StateAction = windows.WTD_STATEACTION_CLOSE
		windows.WinVerifyTrustEx(windows.InvalidHWND, &windows.WINTRUST_ACTION_GENERIC_VERIFY_V2, &data)
	}()
	if err != nil {
		return "", fmt.Errorf("%s has no valid signature: %w", path, err)
	}
	provider, _, _ := procProvider.Call(uintptr(data.StateData))
	if provider == 0 {
		return "", errors.New("assist: Windows gave no signature")
	}
	signer, _, _ := procSigner.Call(provider, 0, 0, 0)
	if signer == 0 {
		return "", errors.New("assist: Windows gave no signer")
	}
	first, _, _ := procSignerCert.Call(signer, 0)
	if first == 0 {
		return "", errors.New("assist: Windows gave no certificate")
	}
	cert := (*(**providerCert)(unsafe.Pointer(&first))).cert
	var text [512]uint16
	windows.CertGetNameString(cert, windows.CERT_NAME_SIMPLE_DISPLAY_TYPE, 0, nil, &text[0], uint32(len(text)))
	who := windows.UTF16ToString(text[:])
	if who == "" {
		return "", errors.New("assist: the certificate has no name")
	}
	return who, nil
}
