package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const grokMetaMaxBytes = 1 << 20

type grokMetaFile struct {
	CreatedAtMs    int64    `json:"createdAtMs"`
	WorkspacePaths []string `json:"workspacePaths"`
}

func grokMeta(dir string) (started time.Time, cwd string) {
	path := filepath.Join(dir, "meta.json")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > grokMetaMaxBytes {
		return time.Time{}, ""
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return time.Time{}, ""
	}
	var meta grokMetaFile
	if err := json.Unmarshal(data, &meta); err != nil {
		return time.Time{}, ""
	}
	for _, p := range meta.WorkspacePaths {
		if p != "" {
			cwd = p
			break
		}
	}
	if meta.CreatedAtMs != 0 {
		started = time.UnixMilli(meta.CreatedAtMs).UTC()
	}
	return started, cwd
}
