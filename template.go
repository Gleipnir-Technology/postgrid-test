package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
)

func loadTemplatesMap() (map[string]string, error) {
	templates := make(map[string]string)

	err := filepath.Walk("./template", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if !info.IsDir() {
			// Store in map using the path as key
			content, err := ioutil.ReadFile(path)
			if err != nil {
				return fmt.Errorf("Failed to read %s: %w", path, err)
			}
			templates[path] = string(content)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return templates, nil
}
