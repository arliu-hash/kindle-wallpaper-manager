package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

// OPENFILENAMEW from commdlg.h. Keep Go pointers typed for the duration of
// this synchronous call. OFN_NOCHANGEDIR protects relative output paths.
type openFilename struct {
	size                           uint32
	owner, instance                uintptr
	filter, custom                 *uint16
	maxCustom, index               uint32
	file                           *uint16
	maxFile                        uint32
	name                           *uint16
	maxName                        uint32
	dir, title                     *uint16
	flags                          uint32
	offset, extension              uint16
	defExt                         *uint16
	data, hook, template, reserved uintptr
	reservedWord, extra            uint32
}

func init() { picker = pickWindows }
func pickWindows() ([]string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	dll := syscall.NewLazyDLL("comdlg32.dll")
	filter := utf16.Encode([]rune("PNG / JPEG\x00*.png;*.jpg;*.jpeg\x00\x00"))
	title, _ := syscall.UTF16PtrFromString("选择壁纸图片（可多选）")
	buf := make([]uint16, 65536)
	const explorer, multi, fileExists, pathExists, noChangeDir, hideReadOnly = 0x80000, 0x200, 0x1000, 0x800, 0x8, 0x4
	ofn := openFilename{filter: &filter[0], index: 1, file: &buf[0], maxFile: uint32(len(buf)), title: title, flags: explorer | multi | fileExists | pathExists | noChangeDir | hideReadOnly}
	ofn.size = uint32(unsafe.Sizeof(ofn))
	ok, _, _ := dll.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&ofn)))
	runtime.KeepAlive(ofn)
	if ok == 0 {
		code, _, _ := dll.NewProc("CommDlgExtendedError").Call()
		if code != 0 {
			return nil, fmt.Errorf("选择文件失败 (0x%x)，请尝试少选几张", code)
		}
		return nil, nil
	}
	return selected(buf), nil
}
