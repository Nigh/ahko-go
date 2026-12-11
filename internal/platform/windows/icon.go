//go:build windows && (amd64 || arm64)

package windows

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	iconShell32 = syscall.NewLazyDLL("shell32.dll")
	iconOle32   = syscall.NewLazyDLL("ole32.dll")
	iconGDI32   = syscall.NewLazyDLL("gdi32.dll")

	createShellItem = iconShell32.NewProc("SHCreateItemFromParsingName")
	coInitializeSTA = iconOle32.NewProc("CoInitializeEx")
	coUninitialize  = iconOle32.NewProc("CoUninitialize")
	deleteIconDIB   = iconGDI32.NewProc("DeleteObject")
	getIconDIB      = iconGDI32.NewProc("GetObjectW")

	iidShellItemImageFactory = iconGUID{Data1: 0xbcc18b79, Data2: 0xba16, Data3: 0x442f, Data4: [8]byte{0x80, 0xc4, 0x8a, 0x59, 0xc3, 0x0c, 0x46, 0x3b}}
)

type iconGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type iconDIBSection struct {
	bmType, bmWidth, bmHeight, bmWidthBytes int32
	bmPlanes, bmBitsPixel                   uint16
	bmBits                                  uintptr
	biSize                                  uint32
	biWidth, biHeight                       int32
	rest                                    [7]uint32
	_                                       [3]uint32
	_                                       uintptr
	_                                       uint32
}

// FileIcon extracts Shell icons on a COM worker, not MyGo's UI thread.
func FileIcon(path string, size int) ([]byte, error) {
	if size <= 0 || size > 1024 {
		return nil, fmt.Errorf("icon size out of range: %d", size)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := coInitializeSTA.Call(0, 2)
	if failedHRESULT(hr) {
		return nil, fmt.Errorf("CoInitializeEx failed: HRESULT %#08x", uint32(hr))
	}
	defer coUninitialize.Call()

	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	var factory uintptr
	hr, _, _ = createShellItem.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&iidShellItemImageFactory)), uintptr(unsafe.Pointer(&factory)))
	if factory != 0 {
		defer releaseIconCOM(factory)
	}
	if failedHRESULT(hr) || factory == 0 {
		return nil, fmt.Errorf("find Shell icon for %q: HRESULT %#08x", path, uint32(hr))
	}

	var bitmap uintptr
	requested := uintptr(uint32(size)) | uintptr(uint32(size))<<32
	hr = callIconCOM(factory, 3, requested, 0x4, uintptr(unsafe.Pointer(&bitmap)))
	if bitmap != 0 {
		defer deleteIconDIB.Call(bitmap)
	}
	if failedHRESULT(hr) || bitmap == 0 {
		return nil, fmt.Errorf("extract Shell icon for %q: HRESULT %#08x", path, uint32(hr))
	}
	img, err := iconImageFromDIB(bitmap)
	if err != nil {
		return nil, err
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

func iconImageFromDIB(bitmap uintptr) (*image.NRGBA, error) {
	var section iconDIBSection
	r, _, _ := getIconDIB.Call(bitmap, unsafe.Sizeof(section), uintptr(unsafe.Pointer(&section)))
	w, h, stride := int(section.bmWidth), int(section.bmHeight), int(section.bmWidthBytes)
	if r == 0 || section.bmBits == 0 || section.bmBitsPixel != 32 || w <= 0 || h <= 0 || w > (64<<20)/4 || stride < 4*w || h > (64<<20)/stride {
		return nil, fmt.Errorf("unsupported Shell icon bitmap: %dx%d, %d bits", w, h, section.bmBitsPixel)
	}
	src := unsafe.Slice((*byte)(nativeIconPointer(section.bmBits)), stride*h)
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		row := y
		if section.biHeight > 0 {
			row = h - 1 - y
		}
		s, dst := src[row*stride:], img.Pix[y*img.Stride:]
		for x := 0; x < w; x++ {
			dst[4*x], dst[4*x+1], dst[4*x+2], dst[4*x+3] = s[4*x+2], s[4*x+1], s[4*x], s[4*x+3]
		}
	}
	return img, nil
}

//go:uintptrescapes
func callIconCOM(object uintptr, method int, args ...uintptr) uintptr {
	vtable := *(*uintptr)(nativeIconPointer(object))
	entry := *(*uintptr)(unsafe.Add(nativeIconPointer(vtable), method*int(unsafe.Sizeof(uintptr(0)))))
	var callArgs [5]uintptr
	callArgs[0] = object
	n := copy(callArgs[1:], args)
	result, _, _ := syscall.SyscallN(entry, callArgs[:n+1]...)
	return result
}

func releaseIconCOM(object uintptr) {
	callIconCOM(object, 2)
}

func nativeIconPointer(address uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&address))
}

func failedHRESULT(hr uintptr) bool { return int32(uint32(hr)) < 0 }
