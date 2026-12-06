//go:build df33bench && df36bench && df42bench

package main

// DF42 Phase A: per-route attribution of warm and cold engine-only reads on a kept lane store.
// DF42_STORE=dir DF42_N=reads-per-cell DF42_OUT=jsonl DF42_TAG=label. Every range is checked against the
// object's whole body, which is checked against the manifest SHA-256 (the oracle).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/rand/v2"
	"os"
	"runtime/pprof"
	"strconv"
	"testing"
	"time"
)

type df42Obj struct {
	man   manifestV1
	route string
	whole []byte
}

func df42Route(s *Store, man manifestV1) string {
	sha, err := decodeHexSHA256(man.ObjectSHA256)
	if err != nil {
		return "nosha"
	}
	rec, err := s.authLoad(sha)
	if err != nil {
		return "err"
	}
	if rec == nil {
		return "cdc"
	}
	switch rec.Form {
	case authFormPin:
		return "pin"
	case authFormRep:
		return "rep"
	}
	c := s.newAuthScanCtx()
	defer c.close()
	blob := newPieceSeq(c, rec.Pieces)
	var m [4]byte
	blob.ReadAt(m[:], 0)
	switch string(m[:]) {
	case wMagicZW1, wMagicZW2:
		return "zw12"
	case wMagicZW3:
		return "zw3"
	case ncNumcore_zMagic:
		return "zn7"
	}
	return "xd"
}

func df42ReadAll(t *testing.T, s *Store, man manifestV1, off, n int64, dst []byte) []byte {
	rd := s.openObjectReader(man, byteRange{off, off + n - 1})
	defer rd.close()
	dst = dst[:0]
	for {
		b, err := rd.next()
		dst = append(dst, b...)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func df42Objects(t *testing.T, s *Store) []df42Obj {
	page, err := s.ListObjectsV2("b", "", "", "", 1000000)
	if err != nil {
		t.Fatal(err)
	}
	var out []df42Obj
	for _, o := range page.contents {
		_, cur, err := s.HeadObject("b", o.key)
		if err != nil {
			t.Fatal(err)
		}
		vs, err := df20Versions(s, o.key)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range vs {
			man, err := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
			if err != nil {
				t.Fatal(err)
			}
			if man.TotalLength == 0 {
				continue
			}
			w := df42ReadAll(t, s, man, 0, man.TotalLength, nil)
			if sum := sha256.Sum256(w); hex.EncodeToString(sum[:]) != man.ObjectSHA256 {
				t.Fatalf("%s: whole read digest mismatch", o.key)
			}
			route := df42Route(s, man)
			if man.ManifestUUID != cur.ManifestUUID {
				route = "hist-" + route
			}
			out = append(out, df42Obj{man: man, route: route, whole: w})
		}
	}
	return out
}

func TestDF42Attr(t *testing.T) {
	dir := os.Getenv("DF42_STORE")
	if dir == "" {
		t.Skip("DF42_STORE unset")
	}
	n, _ := strconv.Atoi(os.Getenv("DF42_N"))
	n = max(n, 50)
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	objs := df42Objects(t, s)
	by := map[string][]df42Obj{}
	for _, o := range objs {
		by[o.route] = append(by[o.route], o)
	}
	var w *os.File
	if p := os.Getenv("DF42_OUT"); p != "" {
		w, _ = os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		defer w.Close()
	}
	buf := make([]byte, 0, 4<<20)
	for route, os_ := range by {
		var bytesTot int64
		for _, o := range os_ {
			bytesTot += o.man.TotalLength
		}
		for _, cell := range []struct {
			name string
			size int64
			cold bool
		}{{"r4k-warm", 4096, false}, {"r64k-warm", 64 << 10, false}, {"r1m-warm", 1 << 20, false}, {"whole-warm", 0, false}, {"r4k-cold", 4096, true}} {
			r := rand.New(rand.NewPCG(42, uint64(len(cell.name))))
			reads := n
			if cell.size == 0 || cell.size >= 1<<20 {
				reads = max(20, n/10)
			}
			if cell.cold {
				reads = max(20, n/5)
			}
			read := func() {
				o := os_[r.IntN(len(os_))]
				sz := cell.size
				if sz == 0 || sz > o.man.TotalLength {
					sz = o.man.TotalLength
				}
				off := r.Int64N(o.man.TotalLength - sz + 1)
				if cell.cold {
					df36Purge(s)
				}
				buf = df42ReadAll(t, s, o.man, off, sz, buf)
				if !bytes.Equal(buf, o.whole[off:off+sz]) {
					t.Fatalf("%s %s: range [%d,+%d) differs from the oracle", route, cell.name, off, sz)
				}
			}
			if !cell.cold {
				for range min(reads, 100) {
					read()
				}
			}
			var pf *os.File
			if d := os.Getenv("DF42_PROFDIR"); d != "" && !cell.cold {
				pf, _ = os.Create(d + "/" + os.Getenv("DF42_TAG") + "-" + route + "-" + cell.name + ".prof")
				pprof.StartCPUProfile(pf)
			}
			st := df36Measure(func() []time.Duration {
				var lat []time.Duration
				for range reads {
					t0 := time.Now()
					read()
					lat = append(lat, time.Since(t0))
				}
				return lat
			})
			if pf != nil {
				pprof.StopCPUProfile()
				pf.Close()
			}
			row := df36Row(st)
			row["tag"], row["route"], row["cell"], row["objects"], row["route_bytes"] = os.Getenv("DF42_TAG"), route, cell.name, len(os_), bytesTot
			b, _ := json.Marshal(row)
			t.Logf("%s", b)
			if w != nil {
				w.Write(append(b, '\n'))
			}
		}
	}
}

// TestDF42Shape prints the frame geometry of every XD record of DF42_STORE: frames, span, stored
// payload, decoded operations and the decoded program bytes a frame holds.
func TestDF42Shape(t *testing.T) {
	dir := os.Getenv("DF42_STORE")
	if dir == "" {
		t.Skip("DF42_STORE unset")
	}
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, o := range df42Objects(t, s) {
		if o.route != "xd" {
			continue
		}
		sha, _ := decodeHexSHA256(o.man.ObjectSHA256)
		rec, _ := s.authLoad(sha)
		c := s.newAuthScanCtx()
		b, _, err := c.body(sha, 0, 1)
		if err != nil {
			t.Fatal(err)
		}
		d := b.(*authDeltaBody)
		var ops, plen, span int
		modes := map[byte]int{}
		t0 := time.Now()
		for i, f := range d.hdr.frames {
			fo, err := d.loadFrame(i)
			if err != nil {
				t.Fatal(err)
			}
			ops += len(fo)
			plen += int(f.plen)
			span += int(f.span)
			modes[f.mode]++
		}
		t.Logf("xd size=%d depth=%d bases=%d frames=%d plen=%d ops=%d ops/frame=%d modes=%v decodeAll=%v", rec.Size, rec.Depth, len(rec.Bases),
			len(d.hdr.frames), plen, ops, ops/max(1, len(d.hdr.frames)), modes, time.Since(t0))
		c.close()
	}
}
