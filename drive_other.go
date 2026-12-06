//go:build !windows

package main

func listDrives() []driveInfo                       { return []driveInfo{} }
func openSource(string) (volume, error)             { return volume{}, errSource }
func restorePhotos(uint32, []photo) (string, error) { return "", errDestination }
