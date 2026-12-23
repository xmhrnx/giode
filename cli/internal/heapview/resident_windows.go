package heapview

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var processMemoryInfo = windows.NewLazySystemDLL("psapi.dll").NewProc("GetProcessMemoryInfo")

// resident returns the process working set, including shared pages.
func resident(pid int) int64 {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION|windows.PROCESS_VM_READ, false, uint32(pid))
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	// PROCESS_MEMORY_COUNTERS from psapi.h.
	var counters struct {
		Size, PageFaultCount                                     uint32
		PeakWorkingSet, WorkingSet                               uintptr
		PeakPagedPool, PagedPool, PeakNonPagedPool, NonPagedPool uintptr
		PageFile, PeakPageFile                                   uintptr
	}
	counters.Size = uint32(unsafe.Sizeof(counters))
	ok, _, _ := processMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&counters)), uintptr(counters.Size))
	if ok == 0 {
		return 0
	}
	return int64(counters.WorkingSet)
}
