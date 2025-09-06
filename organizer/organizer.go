package organizer

import (
	"os"
	"path/filepath"
	"strings"
)


var categories = map[string][]string{
	"Images": {"jpg", "jpeg", "png", "gif"},
	"Docs":   {"pdf", "docx", "txt", "xlsx"},
	"Music":  {"mp3", "wav"},
	"Videos": {"mp4", "mkv", "mov"},
	"Others": {},
}

func GetCategory(ext string) string {
	ext = strings.ToLower(ext)
	for category, exts := range categories {
		for _, e := range exts {
			if e == ext {
				return category
			}
		}
	}
	return "Others"
}

// Organize scans the directory and returns how files would look after organization.
// If apply = true → it also moves files into category folders.
// If apply = false → it just simulates (no changes made).
func Organize(targetDir string, apply bool) (map[string][]string, error) {
	files, err := os.ReadDir(targetDir)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]string)

	for _, f := range files {
		if f.IsDir() {
			continue
		}

		ext := strings.TrimPrefix(filepath.Ext(f.Name()), ".")
		category := GetCategory(ext)

		// Add file to result structure
		result[category] = append(result[category], f.Name())

		if apply {
			// Create category folder if needed
			destFolder := filepath.Join(targetDir, category)
			if err := os.MkdirAll(destFolder, os.ModePerm); err != nil {
				return nil, err
			}

			// Move file
			oldPath := filepath.Join(targetDir, f.Name())
			newPath := filepath.Join(destFolder, f.Name())
			if err := os.Rename(oldPath, newPath); err != nil {
				return nil, err
			}
		}
	}

	return result, nil
}

// Scan shows the current unorganized structure (before organizing).
func Scan(targetDir string) (map[string][]string, error) {
	files, err := os.ReadDir(targetDir)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]string)

	for _, f := range files {
		if f.IsDir() {
			continue
		}
		ext := strings.TrimPrefix(filepath.Ext(f.Name()), ".")
		category := GetCategory(ext)
		result[category] = append(result[category], f.Name())
	}

	return result, nil
}
