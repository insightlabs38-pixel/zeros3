package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func (g *nsGen) ma1300LegacyDecode(payload []byte) ([]*historyVersionEntry, error) {
	r := nsReader{b: payload, strs: g.strs}
	n := r.uv()
	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return nil, errNSCorrupt
	}
	out := make([]*historyVersionEntry, 0, n)
	var seq uint64
	for range n {
		fl := r.take(1)
		if r.err != nil {
			return nil, r.err
		}
		flags := fl[0]
		v := &historyVersionEntry{}
		seq += r.uv()
		v.seq = seq
		if flags&nsFlagUTC != 0 {
			sec, n := binary.Varint(r.b)
			if n < 1 {
				return nil, errNSCorrupt
			}
			r.b = r.b[n:]
			v.archivedAt = time.Unix(sec, int64(r.uv())).UTC()
		} else if err := v.archivedAt.UnmarshalBinary(r.lenBytes()); err != nil {
			return nil, err
		}
		v.reason = r.ref()
		v.contentType = r.ref()
		copy(v.manifestSHA256[:], r.take(sha256.Size))
		v.size = int64(r.uv())
		v.manifestUUID, v.etag = r.identity(flags)
		switch {
		case flags&nsFlagVersionID == 0:
			v.versionID = v.manifestUUID
		case flags&nsFlagIDUUID != 0:
			if raw := r.take(16); r.err == nil {
				v.versionID = string(nsAppendUUID(nil, raw))
			}
		default:
			v.versionID = string(r.lenBytes())
		}
		if r.err != nil || v.size < 0 {
			return nil, errNSCorrupt
		}
		out = append(out, v)
	}
	if len(r.b) != 0 {
		return nil, errNSCorrupt
	}
	return out, nil
}

func TestMA1300SharedHistoryValidWirePortfolio(t *testing.T) {
	fixed := time.FixedZone("offset", 5*3600+30*60)
	var seed []string
	for i := range nsDictMax {
		seed = append(seed, fmt.Sprintf("unused-dictionary-%03d", i))
	}
	at := time.Unix(126000, 0).UTC()
	checked, lookups, guards := 0, 0, 0
	for cohort := range 160 {
		var base []string
		if cohort%2 != 0 {
			base = seed
		}
		d := newNSDict(base)
		var previous uint64
		var wantRows []*historyVersionEntry
		for row := range 5 + cohort%21 {
			uuid := fmt.Sprintf("00000000-0000-4000-8000-%012x", cohort*32+row+1)
			if row%3 == 1 {
				uuid = fmt.Sprintf("legacy-manifest-%d/%d", cohort, row)
			}
			vid := uuid
			if row%4 == 1 {
				vid = fmt.Sprintf("eeeeeeee-0000-4000-8000-%012x", cohort*32+row+1)
			}
			if row%4 == 2 {
				vid = fmt.Sprintf("legacy-version-%d/%d", cohort, row)
			}
			if row == 4 && cohort%7 == 0 {
				vid = wantRows[0].versionID
			}
			when := time.Unix(125000+int64(row*123), int64(row)*1987).UTC()
			if row%3 == 0 {
				when = when.In(fixed)
			}
			seq := previous + 1 + uint64(row%5)
			if row == 2 && cohort%5 == 0 {
				seq = previous
			}
			previous = seq
			etag := fmt.Sprintf("%032x", row+1)
			if row%3 == 2 {
				etag = fmt.Sprintf("legacy-tag-%d", row)
			}
			wantRows = append(wantRows, &historyVersionEntry{
				versionID: vid, manifestUUID: uuid, etag: etag, contentType: fmt.Sprintf("application/example-%d", row%4),
				seq: seq, archivedAt: when, reason: fmt.Sprintf("reason-%d", row%4), size: int64(row * 1377),
				manifestSHA256: sha256.Sum256([]byte(uuid)),
			})
		}
		payload, e := d.appendHistory(nil, wantRows)
		mustOK(t, e)
		g := &nsGen{strs: d.strs}
		old, e := g.ma1300LegacyDecode(payload)
		mustOK(t, e)
		got, e := g.decodeHistory(payload)
		mustOK(t, e)
		if !reflect.DeepEqual(old, got) {
			t.Fatal("valid reification differs", cohort)
		}
		checked += len(old)
		for _, id := range []string{old[0].versionID, old[len(old)/2].versionID, old[len(old)-1].versionID, "not-an-existing-version"} {
			var expected *historyVersionEntry
			for _, v := range old {
				if v.versionID == id {
					expected = v
					break
				}
			}
			actual, e := g.findHistoryInRow(payload, id)
			mustOK(t, e)
			if !reflect.DeepEqual(actual, expected) {
				t.Fatal("valid point changed", cohort, id)
			}
			lookups++
		}
		for _, keep := range []*int{nil, pruneKeep(0), pruneKeep(4), pruneKeep(33)} {
			for _, cutoff := range []*time.Time{nil, &at} {
				prefix := []historyPruneVersion{{Key: "prior result"}}
				out, count, ordered, e := projectHistoryPrune(prefix, payload, d.strs, "b", []byte("a/b"), keep, cutoff)
				mustOK(t, e)
				if count != len(old) {
					t.Fatal("record count differs", cohort)
				}
				if cohort%5 == 0 {
					if ordered || !reflect.DeepEqual(out, prefix) {
						t.Fatal("tied fallback did not preserve prefix", cohort, ordered, out)
					}
				} else {
					expected := append([]historyPruneVersion(nil), prefix...)
					for _, v := range selectPruneVersions(old, keep, cutoff) {
						expected = append(expected, historyPruneVersion{Bucket: "b", Key: "a/b", VersionID: v.versionID, Size: v.size, ArchivedAt: v.archivedAt.UTC(), Reason: v.reason, seq: v.seq, manSHA: v.manifestSHA256})
					}
					if !ordered || !reflect.DeepEqual(expected, out) {
						t.Fatal("valid prune projection changed", cohort)
					}
				}
				guards++
			}
		}
	}
	t.Logf("valid_encodings=160 exact_rows=%d point_checks=%d prune_checks=%d", checked, lookups, guards)
}

func TestMA1300CheckpointCLIHistoryRestore(t *testing.T) {
	g1CDCSpecific(t, "layout")
	root, s := pruneFixture(t, []string{"k"}, 5)
	old, _, e := s.ListVersions("b", "k")
	mustOK(t, e)
	want := old[0]
	mustOK(t, s.nsConsolidate(true))
	mustOK(t, s.Close())
	s, e = OpenStore(root)
	mustOK(t, e)
	s.mu.Lock()
	_, overlay := s.ns.histMut.find(nsKey("b", "k"))
	_, persisted, e := s.ns.hist.get(nsKey("b", "k"))
	s.mu.Unlock()
	mustOK(t, e)
	if !persisted || overlay {
		t.Fatal("CLI control not checkpoint-backed")
	}
	mustOK(t, s.Close())
	bin := buildZeros3Binary(t)
	out, stderr, rc := runZeros3CLI(t, bin, "restore", "-store", root, "-bucket", "b", "-key", "k", "-version", want.versionID)
	if rc != 0 {
		t.Fatal("restore CLI", rc, out, stderr)
	}
	s, e = OpenStore(root)
	mustOK(t, e)
	defer s.Close()
	got, body, e := s.GetObject("b", "k")
	mustOK(t, e)
	if got.manifestSHA256 != want.manifestSHA256 || string(body) != "k generation 0" {
		t.Fatal("checkpoint-backed CLI restore changed")
	}
}
