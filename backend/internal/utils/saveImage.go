package utils

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

func SaveImage(dir, key string, src io.Reader) (err error) {
	path := filepath.Join(dir, key)
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, dst.Close())
		if err != nil {
			os.Remove(path)
		}
	}()
	_, err = io.Copy(dst, src)
	return err
}

func RemoveImage(dir, key string) error {
	return os.Remove(filepath.Join(dir, key))
}
