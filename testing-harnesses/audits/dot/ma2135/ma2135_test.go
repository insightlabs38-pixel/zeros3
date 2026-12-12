package main

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMA2135AuthorityTailAcrossRealGroupRollover(t *testing.T) {
	paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), "nginx-*.tar.gz"))
	if e != nil || len(paths) != 4 {
		t.Fatal("official pinned nginx data")
	}
	data := lr651Tar(t, paths[1])
	var names []string
	for k, v := range data {
		if len(v) >= 48<<10 {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	if len(names) == 0 {
		t.Fatal("big source fixture")
	}
	payload := data[names[0]][:32<<10]
	l := newAuthLab(t)
	l.put("body", payload)
	mustOK(t, l.s.ensureFeature(agFeature))
	key := sha256.Sum256(payload)
	rec := &authRecord{SHA: key, Size: int64(len(payload)), Form: authFormPin}
	for off := 0; off < len(payload); off += 512 {
		b := payload[off : off+512]
		sha, e := l.s.casWrite(b)
		if e != nil {
			t.Fatal(e)
		}
		rec.Pieces = append(rec.Pieces, authPiece{sha, int64(len(b))})
	}
	write := func() {
		rec.Gen++
		if e := l.s.authPublish(rec); e != nil {
			t.Fatal("exact durable generation", e)
		}
	}
	write()
	for i := 0; i < 800; i++ {
		x := &l.s.auth.ag
		s := x.groups[x.last]
		if s != nil && !s.sealed && s.size >= agTargetBytes-(32<<10) {
			break
		}
		write()
		if i == 799 {
			t.Fatal("near rollover group never formed")
		}
	}
	group := l.s.auth.ag.last
	initial := l.s.auth.ag.groups[group].size
	if initial >= agTargetBytes || initial < agTargetBytes-(32<<10) {
		t.Fatal("wrong initial group extent", initial)
	}
	readers := [2]*Store{}
	for i := range readers {
		s, e := OpenStoreShared(l.dir)
		if e != nil {
			t.Fatal(e)
		}
		readers[i] = s
		defer s.Close()
		v, e := s.authLoad(key)
		if e != nil || v == nil || v.Gen != rec.Gen {
			t.Fatal("exact previous version", e)
		}
	}
	saw := false
	for i := 0; i < 26; i++ {
		write()
		var locs [2]agLoc
		for j, rd := range readers {
			loc, known, e := rd.agLookup(key)
			if e != nil || !known {
				t.Fatal("exact group lookup", j, e)
			}
			locs[j] = loc
			v, e := rd.authLoad(key)
			if e != nil || v == nil || v.Gen != rec.Gen || !slices.Equal(v.Pieces, rec.Pieces) {
				t.Fatal("no missed published record", j, rec.Gen, e)
			}
		}
		want, known, e := l.s.agLookup(key)
		if e != nil || !known || locs[0] != want {
			t.Fatal("authoritative writer offset differs", locs, want, e)
		}
		if locs[0] != locs[1] {
			t.Fatal("absolute frame address changed", locs)
		}
		if locs[0].seq > group {
			saw = true
		}
	}
	if !saw {
		t.Fatal("did not cross real group rotation")
	}
	for _, rd := range readers {
		_, got, e := rd.GetObject("b", "body")
		if e != nil || !bytes.Equal(got, payload) {
			t.Fatal("same exact object after group seal", e)
		}
		v, e := rd.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("exact group and authority closure", v, e)
		}
	}
	t.Logf("MA2135 old_seq=%d new_seq=%d initial_group_bytes=%d last_generation=%d", group, l.s.auth.ag.last, initial, rec.Gen)
}
