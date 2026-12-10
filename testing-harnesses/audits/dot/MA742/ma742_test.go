package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type ma742Ref struct {
	id, version string
	sum         [32]byte
}

var ma742Sink []ma742Ref

func ma742Project(payload []byte, dict []string, out []ma742Ref) ([]ma742Ref, error) {
	r := nsReader{b: payload, strs: dict}
	n := r.uv()
	if r.err != nil || n == 0 || n > uint64(len(payload)) {
		return nil, errNSCorrupt
	}
	var u, v [36]byte
	for range n {
		fl := r.take(1)
		if r.err != nil {
			return nil, r.err
		}
		flags := fl[0]
		r.uv() // validated framing; sequence not needed in an unobserved work list
		if flags&nsFlagUTC != 0 {
			_, nx := binary.Varint(r.b)
			if nx < 1 {
				return nil, errNSCorrupt
			}
			r.b = r.b[nx:]
			r.uv()
		} else {
			var dt time.Time
			if e := dt.UnmarshalBinary(r.lenBytes()); e != nil {
				return nil, e
			}
		}
		r.skipRef()
		r.skipRef()
		var h [32]byte
		copy(h[:], r.take(sha256.Size))
		if int64(r.uv()) < 0 {
			r.fail()
		}
		manifest := r.identityUUID(flags, u[:0])
		ver := manifest
		if flags&nsFlagVersionID != 0 {
			if flags&nsFlagIDUUID != 0 {
				if raw := r.take(16); r.err == nil {
					ver = nsAppendUUID(v[:0], raw)
				}
			} else {
				ver = r.lenBytes()
			}
		}
		if r.err != nil {
			return nil, errNSCorrupt
		}
		id := string(manifest)
		version := id
		if flags&nsFlagVersionID != 0 {
			version = string(ver)
		}
		out = append(out, ma742Ref{id: id, version: version, sum: h})
	}
	if len(r.b) != 0 {
		return nil, errNSCorrupt
	}
	return out, nil
}
func TestMA742ProjectedHistory(t *testing.T) {
	p := os.Getenv("MA742_NAMES")
	if p == "" {
		t.Skip("set MA742_NAMES")
	}
	b, e := os.ReadFile(p)
	mustOK(t, e)
	names := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(names) != 2880 {
		t.Fatal("bad corpus")
	}
	const keys = 480
	root := t.TempDir()
	w, e := openStore(root, true, true)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	for i := range keys {
		n := 3
		if i%3 == 0 {
			n = 8
		}
		for rev := 0; rev <= n; rev++ {
			_, e = w.PutObject("b", names[6*i], p1cBody(i*9+rev, 128), "", nil)
			mustOK(t, e)
		}
	}
	w.sealSegments()
	mustOK(t, w.nsConsolidate(true))
	mustOK(t, w.Close())
	r, e := openStore(root, false, true)
	mustOK(t, e)
	defer r.Close()
	table := r.ns.hist
	if table == nil || table.pages() < 2 {
		t.Fatal("expected native checkpoint history")
	}
	var payloads [][]byte
	for pg := range table.pages() {
		raw, e := table.page(pg)
		mustOK(t, e)
		page, e := nsParsePage(raw)
		mustOK(t, e)
		var key []byte
		for pos := 0; pos < len(page.rows); {
			var body []byte
			pos, key, body, e = page.row(pos, key)
			mustOK(t, e)
			payloads = append(payloads, body)
		}
	}
	if len(payloads) != keys {
		t.Fatal("native history row count")
	}
	var inline [][]byte
	d := newNSDict(nil)
	for i := range keys {
		var entries []*historyVersionEntry
		for j := range 5 {
			id := fmt.Sprintf("legacy-manifest-ref-%06d.%d", i, j)
			ver := id
			if j%2 == 0 {
				ver = fmt.Sprintf("legacy-version:%d-%d", i, j)
			}
			var raw [16]byte
			binary.BigEndian.PutUint32(raw[:], uint32(i*67+j))
			if j == 3 {
				ver = string(nsAppendUUID(nil, raw[:]))
			}
			entries = append(entries, &historyVersionEntry{
				manifestUUID: id, versionID: ver, etag: "legacy etag", reason: "archive", contentType: "x-test",
				seq: uint64(j + 1), size: int64(i + 1), archivedAt: time.Unix(int64(i+j), 123456).In(time.FixedZone("fixture", 3600)),
				manifestSHA256: sha256.Sum256([]byte(id)),
			})
		}
		x, e := d.appendHistory(nil, entries)
		mustOK(t, e)
		inline = append(inline, x)
	}
	for _, mode := range []string{"native_compact", "inline_control"} {
		g := table.g
		s := payloads
		if mode == "inline_control" {
			g = &nsGen{strs: d.strs}
			s = inline
		}
		appendFull := func(payload []byte, buf []ma742Ref) ([]ma742Ref, error) {
			xs, e := g.decodeHistory(payload)
			if e != nil {
				return nil, e
			}
			for _, x := range xs {
				buf = append(buf, ma742Ref{id: x.manifestUUID, version: x.versionID, sum: x.manifestSHA256})
			}
			return buf, nil
		}
		var expected []ma742Ref
		for _, row := range s {
			old, e := appendFull(row, nil)
			mustOK(t, e)
			new, e := ma742Project(row, g.strs, nil)
			mustOK(t, e)
			if !slices.Equal(old, new) {
				t.Fatal("projection differs")
			}
			expected = append(expected, old...)
		}
		for round := range 7 {
			for slot := range 3 {
				fast := (round+slot)%2 != 0
				out := make([]ma742Ref, 0, len(expected))
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start, c0 := time.Now(), df61CPU()
				for range 32 {
					out = out[:0]
					for _, row := range s {
						if fast {
							out, e = ma742Project(row, g.strs, out)
						} else {
							out, e = appendFull(row, out)
						}
						if e != nil {
							t.Fatal(e)
						}
					}
					ma742Sink = out
				}
				wall, cpu := time.Since(start), df61CPU()-c0
				runtime.ReadMemStats(&b)
				if !slices.Equal(out, expected) {
					t.Fatal("retained projection data differs")
				}
				t.Logf("MA742 cohort=%s round=%d slot=%d fast=%t rows=%d versions=%d cpu_us=%d wall_us=%d alloc_B=%d mallocs=%d", mode, round, slot, fast, len(s), len(out), cpu.Microseconds(), wall.Microseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
			}
		}
	}
	ma742Sink = nil
}
