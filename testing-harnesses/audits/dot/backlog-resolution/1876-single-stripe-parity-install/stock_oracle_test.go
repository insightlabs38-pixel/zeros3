package main

import (
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
)

func stockInstallPackParity1876(root string, t tier, id [32]byte, sidecar string) (packParityReport, error) {
	var report packParityReport
	formatPath := filepath.Join(root, "FORMAT.json")
	if _, err := os.Stat(formatPath); err != nil {
		return report, err
	}
	lock, err := acquireStoreLock(root, true)
	if err != nil {
		return report, err
	}
	defer lock.release()
	format, err := loadOrInitFormat(root, formatPath)
	if err != nil {
		return report, err
	}
	if t != tierHot {
		if err := checkTierRoot(root, format.StoreID, t); err != nil {
			return report, err
		}
	}
	parent := tierPackDir(root, t)
	packID := hex.EncodeToString(id[:])
	pack := filepath.Join(parent, packID+packFileSuffix)
	info, err := os.Lstat(pack)
	if err != nil {
		return report, err
	}
	if !info.Mode().IsRegular() {
		return report, errors.New("pack to restore must be a regular file")
	}
	stage, err := os.MkdirTemp(parent, ".parity-stage-")
	if err != nil {
		return report, err
	}
	defer os.RemoveAll(stage)
	recovered := filepath.Join(stage, filepath.Base(pack))
	report, err = restorePackParity(pack, sidecar, recovered)
	if err != nil {
		return report, err
	}
	if report.PackID != packID {
		return report, errors.New("parity output belongs to a different pack")
	}
	if report.RestoredBlocks == 0 {
		return report, nil
	}
	backup, err := os.MkdirTemp(parent, ".parity-backup-")
	if err != nil {
		return report, err
	}
	report.BackupPath = filepath.Join(backup, filepath.Base(pack))
	if err := os.Link(pack, report.BackupPath); err != nil {
		os.Remove(backup)
		return report, err
	}
	if err := syncDir(backup); err != nil {
		return report, err
	}
	if err := syncDir(parent); err != nil {
		return report, err
	}
	fireTestHook("parity-install-after-backup")
	if err := os.Rename(recovered, pack); err != nil {
		return report, err
	}
	return report, syncDir(parent)
}
