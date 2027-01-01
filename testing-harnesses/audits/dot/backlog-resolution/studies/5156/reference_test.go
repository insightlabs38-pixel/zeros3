package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type known5156 struct {
	kind byte
	n    int
}

func filtered5156(t *testing.T, raw []byte, known map[[32]byte]known5156) ([]byte, int, int64) {
	t.Helper()
	if !bytes.HasPrefix(raw, []byte(recExportMagic)) {
		t.Fatal("magic")
	}
	start := len(recExportMagic)
	nl := bytes.IndexByte(raw[start:], '\n')
	if nl < 0 {
		t.Fatal("header")
	}
	pos := start + nl + 1
	var out bytes.Buffer
	x := &recExportWriter{w: &out, h: sha256.New()}
	x.write(raw[:pos])
	skipped := 0
	var saved int64
	for {
		if len(raw)-pos < 8 {
			t.Fatal("truncated")
		}
		if string(raw[pos:pos+8]) == recExportEnd {
			if len(raw)-pos != 8+32 {
				t.Fatal("end length")
			}
			h := sha256.Sum256(raw[:pos+8])
			if !bytes.Equal(h[:], raw[pos+8:]) {
				t.Fatal("source trailer")
			}
			break
		}
		if len(raw)-pos < 37 {
			t.Fatal("entry header")
		}
		k := raw[pos]
		n := int(binary.LittleEndian.Uint32(raw[pos+1 : pos+5]))
		d := [32]byte(raw[pos+5 : pos+37])
		pos += 37
		if n <= 0 || n > len(raw)-pos || k < recExNode || k > recExRoot {
			t.Fatal("entry")
		}
		b := raw[pos : pos+n]
		pos += n
		if sha256.Sum256(b) != d {
			t.Fatal("entry proof")
		}
		if v, ok := known[d]; ok && v.kind == recExChunk && k == recExChunk && v.n == n {
			skipped++
			saved += int64(n + 37)
			continue
		}
		x.entry(k, d, b)
	}
	x.write([]byte(recExportEnd))
	x.write(x.h.Sum(nil))
	if x.err != nil || int64(out.Len()) != int64(len(raw))-saved {
		t.Fatal("filtered byte accounting")
	}
	return out.Bytes(), skipped, saved
}
func TestLocalNegotiatedRecordTransfer5156(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	R := os.Getenv("ZS_ROOT5156")
	goRoot := os.Getenv("ZS_GO_ROOT")
	var inv []struct {
		Name   string
		Bytes  int
		SHA256 string
	}
	b, e := os.ReadFile(filepath.Join(R, "studies/5061/out/source.json"))
	must(e)
	must(json.Unmarshal(b, &inv))
	if len(inv) != 256 {
		t.Fatal(len(inv))
	}
	var bodies [][]byte
	for _, v := range inv {
		b, e := os.ReadFile(filepath.Join(goRoot, "src", v.Name))
		must(e)
		h := sha256.Sum256(b)
		if len(b) != v.Bytes || hex.EncodeToString(h[:]) != v.SHA256 {
			t.Fatal(v.Name)
		}
		bodies = append(bodies, b)
	}
	src, e := OpenStore(t.TempDir())
	must(e)
	defer src.Close()
	root, e := src.RecordsCreate("source collection")
	must(e)
	var ops []RecordOp
	for i, v := range inv {
		ops = append(ops, RecordOp{Op: "put", Key: "source/" + v.Name, Value: bodies[i]})
	}
	q, e := src.RecordsCommit(root.ID, &RecordBatch{Expect: root.Gen, Ops: ops})
	must(e)
	root = q.Root
	var full bytes.Buffer
	st, e := src.RecordsExport(&full, root.ID, 0, root.Gen)
	must(e)
	if st.Bytes != int64(full.Len()) {
		t.Fatal("wire size")
	}
	empty := map[[32]byte]known5156{}
	check, skip, _ := filtered5156(t, full.Bytes(), empty)
	if skip != 0 || !bytes.Equal(check, full.Bytes()) {
		t.Fatal("zero known changes native wire")
	}
	for _, N := range []int{0, 128, 230} {
		t.Run(fmt.Sprintf("receiver_has_%d", N), func(t *testing.T) {
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			dst, e := OpenStore(t.TempDir())
			must(e)
			defer dst.Close()
			have, e := dst.RecordsCreate("explicit receiver local collection")
			must(e)
			if N > 0 {
				var b []RecordOp
				for i := 0; i < N; i++ {
					b = append(b, RecordOp{Op: "put", Key: fmt.Sprintf("other-name/%d", i), Value: bodies[i]})
				}
				r, e := dst.RecordsCommit(have.ID, &RecordBatch{Expect: have.Gen, Ops: b})
				must(e)
				have = r.Root
			}
			// The receiver offers only content from a named, verified local collection.
			// No global presence inquiry, no signed owner path, no cross-owner membership.
			h, e := dst.RecordsOpen(have.ID, have.Gen)
			must(e)
			defer h.Close()
			known := map[[32]byte]known5156{}
			must(dst.recNames(have.tree, map[[32]byte]bool{}, true, true, func(k byte, d [32]byte, b []byte) {
				if sha256.Sum256(b) != d {
					t.Fatal("receiver descriptor proof")
				}
				if k == recExChunk {
					got, e := dst.casRead(d)
					must(e)
					if !bytes.Equal(got, b) {
						t.Fatal("receiver exact chunk")
					}
					known[d] = known5156{k, len(b)}
				}
			}))
			wire, skipped, saved := filtered5156(t, full.Bytes(), known)
			if N > 0 && skipped == 0 {
				t.Fatal("no actual common bytes")
			}
			r, e := dst.RecordsImport(bytes.NewReader(wire), false)
			must(e)
			if r.ID != root.ID {
				t.Fatal(r)
			}
			got, e := dst.RecordsRootAt(root.ID, root.Gen)
			must(e)
			if got.commit != root.commit || got.Contents() != root.Contents() {
				t.Fatal("target root mismatch")
			}
			rd, e := dst.RecordsOpen(root.ID, root.Gen)
			must(e)
			for i, v := range inv {
				b, ok, e := rd.Get("source/" + v.Name)
				must(e)
				if !ok || !bytes.Equal(b, bodies[i]) {
					t.Fatal("target value", i)
				}
			}
			must(rd.Close())
			vv, e := dst.Verify(true)
			must(e)
			if !vv.OK() {
				t.Fatal(vv)
			}
			// Exact compact inventory price (SHA256 plus length) only, not a proposed wire protocol.
			receipt := 40 * len(known)
			t.Logf("receiver_source_rows=%d receiver_verified_chunks=%d inventory_bytes=%d full_wire=%d filtered_wire=%d skipped_chunks=%d saved_wire=%d net_after_inventory=%d source_root_exact=true", N, len(known), receipt, len(full.Bytes()), len(wire), skipped, saved, int(saved)-receipt)
			if N == 230 {
				// Normal importer must refuse the same incomplete data on an entirely empty local receiver.
				missing, e := OpenStore(t.TempDir())
				must(e)
				defer missing.Close()
				if _, e = missing.RecordsImport(bytes.NewReader(wire), false); e == nil {
					t.Fatal("missing receiver content accepted")
				}
				if _, e = missing.RecordsRootAt(root.ID, 0); e == nil {
					t.Fatal("incomplete root published")
				}
			}
		})
	}
}
