// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package localapp

import "os"

func PrivateDirectory(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	return os.Chmod(path, 0700)
}
