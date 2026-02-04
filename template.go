package main

import (
	"html/template"
	"os"
	"path/filepath"
)

func loadTemplatesMap() (map[string]*template.Template, error) {
	// Create a map to store templates
	templates := make(map[string]*template.Template)

	// Find all template files
	err := filepath.Walk("./template", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if !info.IsDir() {
			// Parse the template file
			tmpl, err := template.ParseFiles(path)
			if err != nil {
				return err
			}

			// Store in map using the path as key
			templates[path] = tmpl
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return templates, nil
}
