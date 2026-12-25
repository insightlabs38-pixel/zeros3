package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type cell779 struct {
	count int32
	id    [32]byte
	check uint64
}

func mix779(v uint64) uint64 {
	v ^= v >> 30
	v *= 0xbf58476d1ce4e5b9
	v ^= v >> 27
	v *= 0x94d049bb133111eb
	return v ^ (v >> 31)
}
func checksum779(id [32]byte) uint64 {
	a := sha256.Sum256(append([]byte("local-projection-reference/check/v1"), id[:]...))
	return binary.LittleEndian.Uint64(a[:8])
}
func positions779(id [32]byte, n int, seed uint64) [3]int {
	w := n / 3
	var out [3]int
	for i := range out {
		out[i] = i*w + int(mix779(binary.LittleEndian.Uint64(id[i*8:])+seed+uint64(i)*0x9e3779b97f4a7c15)%uint64(w))
	}
	return out
}
func add779(tab []cell779, id [32]byte, ck uint64, sign int32, seed uint64) {
	for _, i := range positions779(id, len(tab), seed) {
		c := &tab[i]
		c.count += sign
		c.check ^= ck
		for j := range id {
			c.id[j] ^= id[j]
		}
	}
}
func pure779(c cell779) bool { return (c.count == 1 || c.count == -1) && c.check == checksum779(c.id) }

type symbol779 struct {
	id    [32]byte
	check uint64
}

func build779(ids []symbol779, n int, seed uint64) []cell779 {
	out := make([]cell779, n)
	for _, id := range ids {
		add779(out, id.id, id.check, 1, seed)
	}
	return out
}
func subtract779(a, b []cell779) {
	for i := range a {
		a[i].count -= b[i].count
		a[i].check ^= b[i].check
		for j := range a[i].id {
			a[i].id[j] ^= b[i].id[j]
		}
	}
}
func decode779(a []cell779, seed uint64) (map[[32]byte]int32, bool) {
	out := map[[32]byte]int32{}
	q := make([]int, 0, len(a))
	for i, c := range a {
		if pure779(c) {
			q = append(q, i)
		}
	}
	for at := 0; at < len(q); at++ {
		i := q[at]
		c := a[i]
		if !pure779(c) {
			continue
		}
		if _, ok := out[c.id]; ok {
			return nil, false
		}
		out[c.id] = c.count
		add779(a, c.id, c.check, -c.count, seed)
		for _, j := range positions779(c.id, len(a), seed) {
			if pure779(a[j]) {
				q = append(q, j)
			}
		}
	}
	for _, c := range a {
		if c != (cell779{}) {
			return nil, false
		}
	}
	return out, true
}

type local779 struct {
	peer  projectionPeer
	entry projectionCacheEntry
	wire  int64
	calls int
	scope projectionScope
}

func peer779(t *projectionTree, side byte) *local779 {
	l := &local779{scope: projectionScope{bucket: "b", boundary: t.boundary}, entry: projectionCacheEntry{tree: t, bucketExists: true, mirror: true}}
	l.entry.token[0] = side
	l.peer.boundary = t.boundary
	l.peer.exchange = func(op byte, token [16]byte, data []byte) ([]byte, error) {
		if op != projectionRootRequest && token != l.entry.token {
			return nil, errProjectionStale
		}
		result, e := projectionQuery(&l.entry, op, data)
		l.wire += int64(len(projectionRequestBody(l.scope, op, token, data)) + len(result) + 32)
		l.calls++
		return result, e
	}
	return l
}
func inventory779(t *testing.T, rows []projectionRow, boundary [32]byte) ([]symbol779, map[[32]byte]projectionRow) {
	ids := make([]symbol779, 0, len(rows))
	by := make(map[[32]byte]projectionRow, len(rows))
	for _, r := range rows {
		id := projectionEntryDigest(boundary, r.key, r.sum)
		if _, ok := by[id]; ok {
			t.Fatal("duplicate digest")
		}
		ids = append(ids, symbol779{id, checksum779(id)})
		by[id] = r
	}
	return ids, by
}
func edits779(t *testing.T, diff map[[32]byte]int32, a, b map[[32]byte]projectionRow) []projectionEdit {
	changes := map[string]projectionEdit{}
	for id, sign := range diff {
		if sign < 0 {
			r, ok := a[id]
			if !ok {
				t.Fatal("bad remove identity")
			}
			changes[r.key] = projectionEdit{key: r.key, remove: true}
		}
	}
	for id, sign := range diff {
		if sign > 0 {
			r, ok := b[id]
			if !ok {
				t.Fatal("bad insert identity")
			}
			changes[r.key] = projectionEdit{key: r.key, sum: r.sum}
		}
	}
	out := make([]projectionEdit, 0, len(changes))
	for _, v := range changes {
		out = append(out, v)
	}
	slices.SortFunc(out, func(x, y projectionEdit) int { return bytes.Compare([]byte(x.key), []byte(y.key)) })
	return out
}
func toolchainRows779(t *testing.T, boundary [32]byte) []projectionRow {
	root := os.Getenv("ZEROS3_BACKLOG_779_GO")
	var rows []projectionRow
	e := filepath.WalkDir(filepath.Join(root, "src"), func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		st, e := d.Info()
		if e != nil {
			return e
		}
		if st.Size() > 256<<10 {
			return nil
		}
		p, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		sum, e := projectionIdentity(syncIdentity{sha: sha256.Sum256(p), known: true, size: int64(len(p)), contentType: "application/octet-stream"})
		if e != nil {
			return e
		}
		rows = append(rows, newProjectionRow(boundary, filepath.ToSlash(rel), sum))
		return nil
	})
	if e != nil || len(rows) < 5000 {
		t.Fatal("toolchain tree", len(rows), e)
	}
	return rows
}
func TestBacklogProjection779(t *testing.T) {
	boundary := sha256.Sum256([]byte("local-projection-reference"))
	genuine := toolchainRows779(t, boundary)
	for _, n := range []int{len(genuine), 100000} {
		var a []projectionRow
		for i := 0; i < n; i++ {
			r := genuine[i%len(genuine)]
			if n != len(genuine) {
				r = newProjectionRow(boundary, fmt.Sprintf("snapshot-%02d/%s", i/len(genuine), r.key), r.sum)
			}
			a = append(a, r)
		}
		for _, d := range []int{0, 4, 32, 256, 2048} {
			t.Run(fmt.Sprintf("n%d/d%d", n, d), func(t *testing.T) {
				// Controlled sparse identity changes using real other-file identities; no actual deletion.
				b := slices.Clone(a)
				for i := 0; i < d; i++ {
					at := i * n / max(1, d)
					r := b[at]
					switch i % 4 {
					case 0:
						r = newProjectionRow(boundary, r.key+"/moved", r.sum)
					case 1:
						r = newProjectionRow(boundary, r.key, a[(at+1)%n].sum)
					case 2:
						r = newProjectionRow(boundary, r.key, a[(at+17)%n].sum)
					case 3:
						r = newProjectionRow(boundary, r.key+"/new", r.sum)
					}
					b[at] = r
				}
				now := time.Now()
				ta, e := newProjectionTree(boundary, a)
				if e != nil {
					t.Fatal(e)
				}
				tb, e := newProjectionTree(boundary, b)
				if e != nil {
					t.Fatal(e)
				}
				treeTime := time.Since(now)
				l, r := peer779(ta, 1), peer779(tb, 2)
				now = time.Now()
				native, e := projectionCompare(&l.peer, &r.peer, false)
				if e != nil {
					t.Fatal("native", e)
				}
				nativeTime := time.Since(now)
				t.Logf("projection779 native n=%d selected=%d requested_changes=%d rounds=%d wire=%d calls=%d trees=%s compare=%s", n, len(native.edits), d, native.rounds, l.wire+r.wire, l.calls+r.calls, treeTime, nativeTime)
				// Equal authenticated roots already finish native and reference in one round.
				if ta.root() == tb.root() {
					if len(native.edits) != 0 {
						t.Fatal("equal root")
					}
					return
				}
				now = time.Now()
				ai, am := inventory779(t, a, boundary)
				bi, bm := inventory779(t, b, boundary)
				inv := time.Since(now)
				for _, seed := range []uint64{1, 19, 73} {
					now = time.Now()
					var diff map[[32]byte]int32
					ok := false
					var wire int64
					rounds := 0
					var cells int
					// Both endpoint sketches need generation in each independent round; no oracle sizing or rateless claim.
					for cap := 24; cap <= 98304; cap *= 2 {
						left, right := build779(ai, cap, seed), build779(bi, cap, seed)
						wire += int64(2*cap*(4+32+8) + 2*(64+32))
						rounds++
						cells = cap
						subtract779(right, left)
						diff, ok = decode779(right, seed)
						if ok {
							break
						}
					}
					if !ok {
						t.Logf("projection779 fallback n=%d d=%d seed=%d attempted_wire=%d", n, d, seed, wire)
						continue
					}
					edits := edits779(t, diff, am, bm)
					if !slices.EqualFunc(edits, native.edits, func(x, y projectionEdit) bool { return x.key == y.key && x.sum == y.sum && x.remove == y.remove }) {
						t.Fatal("native edit mismatch", n, d, seed)
					}
					// Charge IDs to fetch both endpoint rows, row values, and exact native final root proof (no data movement).
					for id, sign := range diff {
						wire += 32
						if sign < 0 {
							wire += int64(len(am[id].key) + 10)
						} else {
							wire += int64(len(bm[id].key) + 10 + 32)
						}
					}
					root := tb.root()
					query := projectionAppendEdits(slices.Clone(root[:]), edits)
					status, e := projectionQuery(&l.entry, projectionVerifyRequest, query)
					if e != nil || !bytes.Equal(status, native.status) {
						t.Fatal("proof", e)
					}
					wire += int64(len(projectionRequestBody(l.scope, projectionVerifyRequest, l.entry.token, query))+len(status)+32) + 192
					t.Logf("projection779 adaptive n=%d d=%d seed=%d diff=%d edits=%d cells=%d rounds=%d approximate_wire=%d inventory=%s encode_peel_proof=%s", n, d, seed, len(diff), len(edits), cells, rounds+2, wire, inv, time.Since(now))
				}
			})
		}
	}
}
