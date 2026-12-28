package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"maps"
	"slices"
	"time"
)

type recoveryDigestWriter3299 struct{ to hash.Hash }

func (w *recoveryDigestWriter3299) Write(b []byte) (int, error) { return w.to.Write(b) }

type recoveryBucketDigest3299 struct {
	setting RecoveryBucket
	root    RecoveryRoot
	h       hash.Hash
}

func recoveryBuckets3299(s *Store, after func()) (settings []RecoveryBucket, roots []RecoveryRoot, seq uint64, at time.Time, err error) {
	s.commitMu.Lock()
	s.journal.mu.Lock()
	seq = s.journal.nextSeq - 1
	poison := s.journal.poisoned
	s.journal.mu.Unlock()
	if poison != nil {
		s.commitMu.Unlock()
		return nil, nil, 0, time.Time{}, poison
	}
	s.mu.Lock()
	by := make(map[string]*recoveryBucketDigest3299, len(s.buckets))
	s.follows.mu.Lock()
	for name, b := range s.buckets {
		by[name] = &recoveryBucketDigest3299{setting: RecoveryBucket{Name: name, Created: b.createdAt.UTC(), Versioning: b.versions, Lifecycle: b.lifecycle.record(), Follows: s.follows.by[name] != nil}, root: RecoveryRoot{Kind: "bucket", ID: name}, h: sha256.New()}
	}
	s.follows.mu.Unlock()
	for _, u := range s.uploads {
		if x := by[u.bucket]; x != nil {
			x.root.Uploads++
		}
	}
	at = time.Now().UTC()
	objs, releaseObj, e := s.nsObjectView("")
	var hist *nsView[[]*historyVersionEntry]
	var releaseHist func()
	if e == nil {
		hist, releaseHist, e = s.nsHistoryView("")
	}
	s.mu.Unlock()
	s.commitMu.Unlock()
	if releaseObj != nil {
		defer releaseObj()
	}
	if releaseHist != nil {
		defer releaseHist()
	}
	if e != nil {
		return nil, nil, 0, time.Time{}, e
	}
	if after != nil {
		after()
	}
	names := slices.Sorted(maps.Keys(by))
	w := &recoveryDigestWriter3299{}
	enc := json.NewEncoder(w)
	for _, name := range names {
		x := by[name]
		w.to = x.h
		if e = enc.Encode(struct {
			Bucket string `json:"bucket"`
			Prefix string `json:"prefix"`
		}{name, ""}); e != nil {
			return nil, nil, 0, time.Time{}, e
		}
	}
	for hist.next() {
		k := bytes.IndexByte(hist.key, 0)
		if k < 0 {
			return nil, nil, 0, time.Time{}, fmt.Errorf("invalid namespace history key")
		}
		x := by[string(hist.key[:k])]
		if x == nil {
			continue
		}
		l, e := hist.value()
		if e != nil {
			return nil, nil, 0, time.Time{}, s.nsFailed(e)
		}
		bySeq := func(a, b *historyVersionEntry) int { return cmp.Compare(a.seq, b.seq) }
		if !slices.IsSortedFunc(l, bySeq) {
			l = slices.SortedFunc(slices.Values(l), bySeq)
		}
		w.to = x.h
		key := string(hist.key[k+1:])
		for _, r := range l {
			row := scopeRow{snapshotEntryV1{key, r.manifestUUID, hex.EncodeToString(r.manifestSHA256[:]), r.size, r.etag, r.contentType}, r.versionID, r.archivedAt.UTC(), r.reason}
			if e = enc.Encode(&row); e != nil {
				return nil, nil, 0, time.Time{}, e
			}
			x.root.Versions++
		}
	}
	if hist.err != nil {
		return nil, nil, 0, time.Time{}, s.nsFailed(hist.err)
	}
	for objs.next() {
		k := bytes.IndexByte(objs.key, 0)
		if k < 0 {
			return nil, nil, 0, time.Time{}, fmt.Errorf("invalid namespace object key")
		}
		x := by[string(objs.key[:k])]
		if x == nil {
			continue
		}
		v, e := objs.value()
		if e != nil {
			return nil, nil, 0, time.Time{}, s.nsFailed(e)
		}
		row := snapshotEntryOf(string(objs.key[k+1:]), v)
		w.to = x.h
		if e = enc.Encode(&row); e != nil {
			return nil, nil, 0, time.Time{}, e
		}
		x.root.Objects++
	}
	if objs.err != nil {
		return nil, nil, 0, time.Time{}, s.nsFailed(objs.err)
	}
	for _, name := range names {
		x := by[name]
		x.root.Commitment = hex.EncodeToString(x.h.Sum(nil))
		settings = append(settings, x.setting)
		roots = append(roots, x.root)
	}
	return settings, roots, seq, at, nil
}
