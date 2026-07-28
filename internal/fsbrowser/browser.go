package fsbrowser

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var ErrBinaryFile = errors.New("binary file")

type Entry struct {
	Name    string
	Path    string
	IsDir   bool
	Size    int64
	ModTime time.Time
}

func ReadDirectory(path string, showHidden bool) (string, []Entry, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", nil, err
	}

	items, err := os.ReadDir(absolute)
	if err != nil {
		return "", nil, err
	}

	entries := make([]Entry, 0, len(items))
	for _, item := range items {
		if !showHidden && strings.HasPrefix(item.Name(), ".") {
			continue
		}
		info, infoErr := item.Info()
		if infoErr != nil {
			continue
		}
		entries = append(entries, Entry{
			Name:    item.Name(),
			Path:    filepath.Join(absolute, item.Name()),
			IsDir:   item.IsDir(),
			Size:    info.Size(),
			ModTime: info.ModTime(),
		})
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return absolute, entries, nil
}

func HomeDirectory() (string, error) {
	return os.UserHomeDir()
}

func Parent(path string) string {
	clean := filepath.Clean(path)
	return filepath.Dir(clean)
}

func ResolveDirectory(current, requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	requested = strings.Trim(requested, "\"'")
	if requested == "" || requested == "~" {
		return HomeDirectory()
	}
	if strings.HasPrefix(requested, "~"+string(filepath.Separator)) {
		home, err := HomeDirectory()
		if err != nil {
			return "", err
		}
		requested = filepath.Join(home, strings.TrimPrefix(requested, "~"+string(filepath.Separator)))
	}
	if !filepath.IsAbs(requested) {
		requested = filepath.Join(current, requested)
	}
	absolute, err := filepath.Abs(requested)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("not a directory: %s", absolute)
	}
	return absolute, nil
}

func Preview(path string, limit int64) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return "", err
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return "", ErrBinaryFile
	}
	truncated := int64(len(data)) > limit
	if truncated {
		data = data[:limit]
	}
	text := string(data)
	if truncated {
		text += "\n\n… preview truncated …"
	}
	return text, nil
}
