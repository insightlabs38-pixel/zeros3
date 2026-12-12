package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func (s *Store) ma2281StockDeadFiles(ep *maintEpoch, rr *reachabilityResult, live *liveSet, budget int) ([]doomedFile, error) {
	var out []doomedFile
	add := func(f doomedFile) bool {
		if len(out) >= budget {
			return false
		}
		out = append(out, f)
		return true
	}
	old := func(fi fs.FileInfo) bool { return fi.ModTime().Before(ep.t0) }
	for _, u := range rr.RepOrphanRoots {
		if fi, err := os.Stat(s.repRootPath(u)); err == nil && old(fi) {
			add(doomedFile{uuidPinKey(u), s.repRootPath(u), fi.Size(), fileRepRoot, [32]byte{}})
		}
	}
	for _, hx := range rr.AuthOrphans {
		sha, err := decodeHexSHA256(hx)
		if err != nil {
			continue
		}
		if loc, known, err := s.agLookup(sha); err == nil && known {
			if loc.kind == agRecordFrame && loc.before(ep.agMark) {
				add(doomedFile{authPinKey(sha), s.agPath(loc.seq), loc.n, fileAuthGrouped, sha})
			}
		} else if fi, err := os.Stat(s.authPath(sha)); err == nil && old(fi) {
			add(doomedFile{authPinKey(sha), s.authPath(sha), fi.Size(), fileAuthBody, sha})
		}
	}
	walk := func(dir string, visit func(path string, d fs.DirEntry) bool) error {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) {
					return nil
				}
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !visit(path, d) {
				return filepath.SkipAll
			}
			return nil
		})
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	err := walk(filepath.Join(s.root, "chunks"), func(path string, d fs.DirEntry) bool {
		sum, ok := hexDigest(d.Name())
		if !ok || live.has(sum) {
			return true
		}
		fi, err := d.Info()
		if err != nil || !old(fi) {
			return true
		}
		return add(doomedFile{sum, path, fi.Size(), fileChunk, [32]byte{}})
	})
	if err != nil {
		return nil, fmt.Errorf("maintenance: scanning chunks: %w", err)
	}
	err = walk(filepath.Join(s.root, "manifests"), func(path string, d fs.DirEntry) bool {
		uuid, ok := strings.CutSuffix(d.Name(), ".json")
		if !ok || rr.refManifest(uuid) {
			return true
		}
		fi, err := d.Info()
		if err != nil || !old(fi) {
			return true
		}
		return add(doomedFile{uuidPinKey(uuid), path, fi.Size(), fileManifest, [32]byte{}})
	})
	if err != nil {
		return nil, fmt.Errorf("maintenance: scanning manifests: %w", err)
	}
	return out, nil
}

func (s *Store) ma2281StockScanLooseLive(referenced map[string]bool) (map[[32]byte]int64, error) {
	out := map[[32]byte]int64{}
	err := filepath.WalkDir(filepath.Join(s.root, "chunks"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() || !referenced[d.Name()] {
			return nil
		}
		sum, herr := decodeHexSHA256(d.Name())
		if herr != nil {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out[sum] = info.Size()
		return nil
	})
	return out, err
}
