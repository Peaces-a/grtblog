//go:build !windows

package handler

import "golang.org/x/sys/unix"

func getDiskInfo(path string) DiskInfo {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return DiskInfo{Path: path}
	}

	bsize := uint64(stat.Bsize)
	all := stat.Blocks * bsize
	free := stat.Bfree * bsize
	used := all - free

	return DiskInfo{
		Path: path,
		All:  all,
		Used: used,
		Free: free,
	}
}
