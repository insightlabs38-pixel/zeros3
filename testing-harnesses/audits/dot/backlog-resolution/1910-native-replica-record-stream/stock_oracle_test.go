package main

import (
	"encoding/json"
	"path/filepath"
)

func stockReplicaWrite1910(r *replicaRecord, path string) error {
	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileDurable(filepath.Dir(path), path, append(b, '\n')); err != nil {
		return err
	}
	return syncDir(filepath.Dir(path))
}
