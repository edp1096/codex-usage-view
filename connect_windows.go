package main

import (
	"os"
	"path/filepath"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
	"usageview/internal/provider"
)

func launchBrowser(url string) {
	r, _, _ := shell.NewProc("ShellExecuteW").Call(hwnd, uintptr(unsafe.Pointer(u("open"))), uintptr(unsafe.Pointer(u(url))), 0, 0, 1)
	if r <= 32 {
		alert("브라우저에서 " + url + " 를 열어 주세요.")
	}
}

// OPENFILENAMEW, including the Windows 2000 extension.
type fileDialog struct {
	size                           uint32
	owner, instance                uintptr
	filter, custom                 *uint16
	maxCustom, index               uint32
	file                           *uint16
	maxFile                        uint32
	title                          *uint16
	maxTitle                       uint32
	initial, caption               *uint16
	flags                          uint32
	offset, extension              uint16
	suffix                         *uint16
	data, hook, template, reserved uintptr
	reserved2, flagsEx             uint32
}

func chooseCodex() {
	source := os.Getenv("CODEX_HOME")
	if source == "" {
		if home, e := os.UserHomeDir(); e == nil {
			source = filepath.Join(home, ".codex")
		}
	}
	filter := utf16.Encode([]rune("Codex (auth.json)\x00auth.json\x00JSON (*.json)\x00*.json\x00\x00"))
	buf := make([]uint16, 32768)
	picker := fileDialog{owner: hwnd, filter: &filter[0], index: 1, file: &buf[0], maxFile: uint32(len(buf)), initial: u(source), caption: u("Codex 로그인 파일 선택 · 액세스 토큰만 가져오기"),
		// Explorer UI, no recent files, existing file and path, preserve current directory.
		flags: 0x80000 | 0x2000000 | 0x1000 | 0x800 | 8 | 4}
	picker.size = uint32(unsafe.Sizeof(picker))
	dll := windows.NewLazySystemDLL("comdlg32.dll")
	ok, _, _ := dll.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&picker)))
	if page != settings || slot != 0 || session == nil {
		return
	}
	if ok == 0 {
		if n, _, _ := dll.NewProc("CommDlgExtendedError").Call(); n != 0 {
			note = "파일 선택 창을 열 수 없습니다."
		}
		return
	}
	path := windows.UTF16ToString(buf)
	key, e := provider.ReadCodexFile(path)
	if e != nil {
		note = e.Error()
		return
	}
	msg := "이 파일의 액세스 토큰으로 Codex 사용량을 조회하고 암호화해 저장합니다. 기존 토큰이 있으면 교체됩니다."
	follow := provider.SameCodexLogin(key, key)
	if follow {
		msg += "\n\n잠그거나 종료하기 전까지 조회 시 선택한 파일에서 같은 계정의 새 토큰을 확인합니다."
	}
	msg += "\n\n계속할까요?"
	if api("MessageBoxW", hwnd, uintptr(unsafe.Pointer(u(msg))), uintptr(unsafe.Pointer(u("Codex 연결"))), 0x124) != 6 || page != settings || slot != 0 || session == nil {
		return
	}
	if !follow {
		path = ""
	}
	verifyCodex(key, path)
}
