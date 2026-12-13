package main

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

func (s *Store) ma2672StockscanSnapshotCatalog(full func(id string) bool, notePage func([32]byte)) (valid []snapshotCatalogEntry, issues []VerifyIssue) {
	dir := filepath.Join(s.root, "snapshots")
	ents, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, []VerifyIssue{{Kind: "invalid", Subject: "snapshots/", Detail: err.Error()}}
	}
	present := make(map[string]bool, len(ents))
	checked := map[[32]byte]bool{} // pages this scan already re-read with their digest
	for _, e := range ents {
		if e.IsDir() {
			issues = append(issues, VerifyIssue{Kind: "invalid", Subject: "snapshots/" + e.Name(), Detail: "unexpected subdirectory in snapshot store"})
			continue
		}
		name := e.Name()
		id := strings.TrimSuffix(name, ".snap")
		if !strings.HasSuffix(name, ".snap") || !validSnapshotID(id) {
			issues = append(issues, VerifyIssue{Kind: "invalid", Subject: "snapshots/" + name, Detail: "unexpected file name in snapshot store"})
			continue
		}
		present[id] = true
		entry, detail, rerr, derr := s.ma2672StockreadSnapshotCatalogEntry(id, filepath.Join(dir, name), full == nil || full(id), notePage, checked)
		if rerr != nil {
			issues = append(issues, VerifyIssue{Kind: "missing", Subject: "snapshot:" + id, Detail: rerr.Error()})
			continue
		}
		if derr != nil {
			issues = append(issues, VerifyIssue{Kind: "corrupt", Subject: "snapshot:" + id, Detail: detail})
			continue
		}
		valid = append(valid, entry)
	}
	sort.Slice(valid, func(i, j int) bool { return valid[i].id < valid[j].id })
	if len(issues) == 0 {
		s.snapMemoRetain(present)
	}
	return valid, issues
}

// ma2672StockreadSnapshotCatalogEntry reads and validates one stored snapshot, reusing a memo when allowed: the
// file is then hashed through a fixed buffer, not held. rerr is a read failure of the descriptor; derr a
// validation failure, with detail the issue text the full scan reports for it.
func (s *Store) ma2672StockreadSnapshotCatalogEntry(id, path string, full bool, notePage func([32]byte), checked map[[32]byte]bool) (e snapshotCatalogEntry, detail string, rerr, derr error) {
	const limit = maxSnapshotPayload + snapshotHeaderSize + 4
	if m := s.snapMemoGet(id); !full && m != nil {
		frame, _, err := hashBoundedFile(path, limit)
		if err != nil {
			return e, "", err, nil
		}
		if m.frame == frame && s.ma2672StocksnapshotPagesIntact(m, notePage, checked) {
			return snapshotCatalogEntry{id: id, memo: m}, "", nil, nil
		}
	}
	data, err := readBoundedFile(path, limit)
	if err != nil {
		return e, "", err, nil
	}
	e, detail, derr = s.decodeSnapshotCatalogEntry(id, data, notePage)
	return e, detail, nil, derr
}

func (s *Store) ma2672StocksnapshotPagesIntact(m *snapshotMemo, notePage func([32]byte), checked map[[32]byte]bool) bool {
	if m.pages == nil {
		return true
	}
	if !slices.Contains(s.formatSnapshot().Features, snapshotPagesFeature) {
		return false
	}
	dir := filepath.Join(s.root, snapshotPagesDir)
	buf := make([]byte, metaPageLimit+1)
	for _, sum := range m.pages {
		if !checked[sum] {
			got, err := hashFileInto(filepath.Join(dir, hex.EncodeToString(sum[:])), buf)
			if err != nil || got != sum {
				return false
			}
			if checked != nil {
				checked[sum] = true
			}
		}
		if notePage != nil {
			notePage(sum)
		}
	}
	return true
}
