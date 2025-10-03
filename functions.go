package main

import (
	"errors"
	"os"
	"path/filepath"
)

func ProjectRootPath() (string, error) {
	path, _ := os.Getwd()
	for path != "" {
		goModPath := filepath.Join(path, "go.mod")
		stat, err := os.Stat(goModPath)
		if err == nil && stat.IsDir() == false {
			return path, nil
		}
		if tmp := filepath.Dir(path); path == tmp {
			break
		} else {
			path = tmp
		}
	}
	return "", errors.New("not found go.mod")
}
