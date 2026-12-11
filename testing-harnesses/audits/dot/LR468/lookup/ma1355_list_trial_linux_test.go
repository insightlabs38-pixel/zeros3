package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

func (s *Store) ma1355CasReadKnown(sum [32]byte, skip map[int32]bool, h *packHandles, st *packState, known []packLoc) ([]byte, error) {
	if s.chunkRetired(sum) {
		return nil, &fs.PathError{Op: "open", Path: s.chunkPath(sum), Err: fs.ErrNotExist}
	}
	var packErr, looseErr error
	var looseData []byte
	looseDone := false
	// A loose chunk is hot, so it is tried before the first warm or cold
	// packed copy; otherwise it follows the hot packed copies.
	loose := func() bool {
		if looseDone {
			return false
		}
		looseDone = true
		var data []byte
		var err error
		for {
			data, err = os.ReadFile(s.chunkPath(sum))
			if err != nil {
				break
			}
			c := s.pub.inFlight(sum)
			if c == nil {
				break
			}
			<-c.done // not durable yet: wait, then read what was left
		}
		if err == nil {
			if got := sha256.Sum256(data); got != sum {
				err = fmt.Errorf("cas: chunk %x is corrupt (%w)", sum, errChunkCorrupt)
			} else {
				looseData = data
				return true
			}
		}
		looseErr = err
		return false
	}
	var locs [4]packLoc
	for retried := false; ; {
		stale := false
		if retried {
			known = st.appendLocs(locs[:0], sum)
		}
		for _, loc := range known {
			if skip[loc.pack] {
				continue
			}
			if loc.tier != tierHot && loose() {
				return looseData, nil
			}
			data, err := st.readPackedT(sum, loc, h, s.packTrace)
			if err == nil {
				return data, nil
			}
			if errors.Is(err, fs.ErrNotExist) && !retried && int(loc.pack) < len(st.packs) && st.packs[loc.pack].open {
				// A segment was sealed (its name moved to packs/) after this snapshot
				// was taken: read again through the current locator.
				if cur := s.refreshAfterSeal(st); cur != st {
					st, stale, packErr = cur, true, nil
					break
				}
			}
			if packErr == nil {
				packErr = err
			}
		}
		if !stale {
			break
		}
		retried = true
	}
	if loose() {
		return looseData, nil
	}
	if packErr != nil && os.IsNotExist(looseErr) {
		return nil, packErr
	}
	if packErr != nil {
		return nil, fmt.Errorf("%w; loose copy: %v", packErr, looseErr)
	}
	return nil, looseErr
}

func (s *Store) ma1355LoadManifest(id string, sha [32]byte, h *packHandles) ([]byte, bool, error) {
	var recErr error
	st := s.packSnap()
	var locs [4]packLoc
	if known := st.appendLocs(locs[:0], sha); len(known) != 0 {
		data, err := s.ma1355CasReadKnown(sha, nil, h, st, known)
		if err == nil {
			return data, true, nil
		}
		recErr = err
	}
	data, err := os.ReadFile(filepath.Join(s.root, "manifests", id+".json"))
	if err != nil && recErr != nil {
		return nil, false, recErr
	}
	return data, false, err
}

func (s *Store) ma1355VerifiedManifest(id string, wantSHA [32]byte, h *packHandles, refs, text bool) (manifestV1, error) {
	data, proven, err := s.ma1355LoadManifest(id, wantSHA, h)
	if err != nil {
		return manifestV1{}, manifestUnavailable(err)
	}
	var man manifestV1
	if isBinaryManifest(data) {
		man, _, err = decodeBinaryManifestCore(data, refs, text)
	} else {
		err = json.Unmarshal(data, &man)
	}
	if err != nil {
		return manifestV1{}, manifestUnavailable(fmt.Errorf("manifest %s is corrupt: %w", id, err))
	}
	if !proven && sha256.Sum256(data) != wantSHA {
		return manifestV1{}, fmt.Errorf("%w: manifest %s hash mismatch", errManifestUnavailable, id)
	}
	return man, nil
}

func (s *Store) ma1355ManifestCreatedAt(obj *objectEntry, h *packHandles) (time.Time, error) {
	if sm := s.mcache.peek(obj.manifestSHA256, obj.manifestUUID); sm != nil {
		return sm.man.CreatedAt, nil
	}
	man, err := s.ma1355VerifiedManifest(obj.manifestUUID, obj.manifestSHA256, h, false, false)
	h.close()
	return man.CreatedAt, err
}
