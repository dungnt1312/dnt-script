package utils

import (
	"fmt"
	"os"
	"runtime"
)

func CheckRoot() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("this command requires root privileges. Run with sudo")
	}
	return nil
}

func IsRoot() bool {
	return os.Geteuid() == 0
}

func GetOS() string {
	return runtime.GOOS
}

func GetArch() string {
	return runtime.GOARCH
}

func FileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

func EnsureDir(path string) error {
	return os.MkdirAll(path, 0755)
}
