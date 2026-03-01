package utils

import (
	"fmt"
	"os"
)

func CheckRoot() error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("this command requires root privileges. Run with sudo")
	}
	return nil
}
