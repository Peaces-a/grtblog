//go:build windows

package handler

import "golang.org/x/sys/windows"

func getDiskInfo(path string) DiskInfo {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return DiskInfo{Path: path}
	}
	var freeAvailable, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(p, &freeAvailable, &total, &totalFree); err != nil {
		return DiskInfo{Path: path}
	}

	return DiskInfo{
		Path: path,
		All:  total,
		Used: total - totalFree,
		Free: totalFree,
	}
}
