package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const removable = 2
const fixed = 3
const readOnly uint32 = 0x80000000
const driveShare uint32 = 1 | 2
const diskLength uint32 = 0x7405c
const deviceNumber uint32 = 0x2d1080

var kernel = syscall.NewLazyDLL("kernel32.dll")
var driveTypeProc = kernel.NewProc("GetDriveTypeW")
var logicalDrivesProc = kernel.NewProc("GetLogicalDrives")
var freeSpaceProc = kernel.NewProc("GetDiskFreeSpaceExW")
var volumeInfoProc = kernel.NewProc("GetVolumeInformationW")
var volumePathProc = kernel.NewProc("GetVolumePathNameW")

func winPtr(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func driveType(letter string) uintptr {
	p := winPtr(letter + `:\`)
	n, _, _ := driveTypeProc.Call(uintptr(unsafe.Pointer(p)))
	return n
}

func listDrives() []driveInfo {
	list := []driveInfo{}
	mask, _, _ := logicalDrivesProc.Call()
	for i := 3; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		letter := string(rune('A' + i))
		if driveType(letter) != removable {
			continue
		}
		p := winPtr(letter + `:\`)
		var size uint64
		n, _, _ := freeSpaceProc.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&size)), 0)
		if n == 0 || size == 0 {
			continue
		}
		name := make([]uint16, 261)
		n, _, _ = volumeInfoProc.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)), 0, 0, 0, 0, 0)
		label := ""
		if n != 0 {
			label = syscall.UTF16ToString(name)
		}
		list = append(list, driveInfo{ID: letter, Label: label, Bytes: size})
	}
	return list
}

func openVolume(letter string, rights uint32) (syscall.Handle, error) {
	return syscall.CreateFile(winPtr(`\\.\`+letter+":"), rights, driveShare, nil, syscall.OPEN_EXISTING, 0, 0)
}

type winDevice struct{ kind, number, partition uint32 }

func identify(h syscall.Handle) (winDevice, error) {
	var d winDevice
	var returned uint32
	err := syscall.DeviceIoControl(h, deviceNumber, nil, 0, (*byte)(unsafe.Pointer(&d)), 12, &returned, nil)
	if err != nil {
		return d, err
	}
	if returned < 12 || d.kind != 7 || d.number == ^uint32(0) {
		return d, errors.New("disk identifier unavailable")
	}
	return d, nil
}
func openSource(letter string) (volume, error) {
	if !validLetter(letter) || driveType(letter) != removable {
		return volume{}, errSource
	}
	h, err := openVolume(letter, readOnly)
	if err != nil {
		if errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
			return volume{}, errAdmin
		}
		return volume{}, errSource
	}
	keep := false
	defer func() {
		if !keep {
			_ = syscall.CloseHandle(h)
		}
	}()
	d, err := identify(h)
	if err != nil {
		return volume{}, errSource
	}
	var size int64
	var returned uint32
	err = syscall.DeviceIoControl(h, diskLength, nil, 0, (*byte)(unsafe.Pointer(&size)), 8, &returned, nil)
	if err != nil || returned < 8 || size < 512 || size%512 != 0 {
		return volume{}, errSource
	}
	f := os.NewFile(uintptr(h), letter+":")
	if f == nil {
		return volume{}, errSource
	}
	keep = true
	return volume{Reader: f, Size: size, Disk: d.number}, nil
}

func restorePhotos(origin uint32, photos []photo) (string, error) {
	home, err := os.UserConfigDir()
	if err != nil {
		return "", errDestination
	}
	resolved, err := filepath.EvalSymlinks(home)
	if err != nil {
		return "", errDestination
	}
	letter := filepath.VolumeName(resolved)
	if len(letter) != 2 || letter[1] != ':' || driveType(letter[:1]) != fixed {
		return "", errDestination
	}
	mount := make([]uint16, 1024)
	n, _, _ := volumePathProc.Call(uintptr(unsafe.Pointer(winPtr(resolved))), uintptr(unsafe.Pointer(&mount[0])), uintptr(len(mount)))
	if n == 0 || !strings.EqualFold(syscall.UTF16ToString(mount), letter+`\`) {
		return "", errDestination
	}
	h, err := openVolume(letter[:1], 0)
	if err != nil {
		return "", errDestination
	}
	d, err := identify(h)
	_ = syscall.CloseHandle(h)
	if err != nil || d.number == origin {
		return "", errDestination
	}
	var free uint64
	n, _, _ = freeSpaceProc.Call(uintptr(unsafe.Pointer(winPtr(resolved))), uintptr(unsafe.Pointer(&free)), 0, 0)
	var need uint64 = 1024 * 1024
	for _, p := range photos {
		need += uint64(len(p.Data))
	}
	if n == 0 || free < need {
		return "", errSpace
	}
	root, err := os.OpenRoot(resolved)
	if err != nil {
		return "", errDestination
	}
	defer root.Close()
	var key [5]byte
	if _, err = rand.Read(key[:]); err != nil {
		return "", errDestination
	}
	dir := "Rescate-Media-" + hex.EncodeToString(key[:])
	if err = root.Mkdir(dir, 0700); err != nil {
		return "", errDestination
	}
	outputPath := filepath.Join(resolved, dir)
	for _, p := range photos {
		name := filepath.Join(dir, fmt.Sprintf("foto-%012x.jpg", p.Offset))
		f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return outputPath, errSave
		}
		num, err := f.Write(p.Data)
		closeErr := f.Close()
		if err != nil || num != len(p.Data) || closeErr != nil {
			_ = root.Remove(name)
			return outputPath, errSave
		}
	}
	return outputPath, nil
}
