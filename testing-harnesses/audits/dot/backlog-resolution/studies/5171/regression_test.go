package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

type known5171 struct {
	kind byte
	n    int
}

func filtered5171(t *testing.T, raw []byte, known map[[32]byte]known5171) ([]byte, int, int64) {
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
func TestLocalKnownInventoryTransfer5171(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	R := os.Getenv("ZS_ROOT5171")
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
	empty := map[[32]byte]known5171{}
	check, skip, _ := filtered5171(t, full.Bytes(), empty)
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
			known := map[[32]byte]known5171{}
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
					known[d] = known5171{k, len(b)}
				}
			}))
			wire, skipped, saved := filtered5171(t, full.Bytes(), known)
			inventory, e := dst.RecordsInventory(have.ID, have.Gen)
			must(e)
			if inventory.ID != have.ID || inventory.Generation != have.Gen || inventory.Commitment != hex.EncodeToString(have.commit[:]) || inventory.Count != len(known) {
				t.Fatal("inventory source binding")
			}
			for _, x := range inventory.Chunks {
				v, ok := known[x.SHA]
				if !ok || x.Length != int64(v.n) {
					t.Fatal("inventory outside selected root")
				}
			}
			var ib bytes.Buffer
			must(writeRecordsKnownInventory(&ib, inventory))
			parsed, e := readRecordsKnownInventory(bytes.NewReader(ib.Bytes()))
			must(e)
			var native bytes.Buffer
			nst, e := src.RecordsExportKnown(&native, root.ID, 0, root.Gen, parsed)
			must(e)
			if !bytes.Equal(native.Bytes(), wire) || nst.Bytes != int64(len(wire)) || nst.KnownChunks != skipped || nst.KnownBytes != saved-int64(skipped*37) {
				t.Fatal("native known export differs from independent filtered ordinary stream", nst, skipped, saved)
			}
			bad := bytes.Clone(ib.Bytes())
			bad[len(bad)-1] ^= 1
			if _, e = readRecordsKnownInventory(bytes.NewReader(bad)); e == nil {
				t.Fatal("bad receipt checksum")
			}
			if _, e = readRecordsKnownInventory(bytes.NewReader(ib.Bytes()[:len(ib.Bytes())-1])); e == nil {
				t.Fatal("truncated receipt")
			}
			if _, e = readRecordsKnownInventory(bytes.NewReader(append(bytes.Clone(ib.Bytes()), 0))); e == nil {
				t.Fatal("trailing receipt")
			}
			if len(parsed.Chunks) > 1 {
				wrong := *parsed
				wrong.Chunks = slices.Clone(parsed.Chunks)
				wrong.Chunks[0].Length++
				changedKnown := map[[32]byte]known5171{}
				for k, v := range known {
					changedKnown[k] = v
				}
				v := changedKnown[wrong.Chunks[0].SHA]
				v.n++
				changedKnown[wrong.Chunks[0].SHA] = v
				want, _, _ := filtered5171(t, full.Bytes(), changedKnown)
				var got bytes.Buffer
				_, e = src.RecordsExportKnown(&got, root.ID, 0, root.Gen, &wrong)
				must(e)
				if !bytes.Equal(got.Bytes(), want) {
					t.Fatal("wrong length omitted known content")
				}
				wrong.Chunks[0], wrong.Chunks[1] = wrong.Chunks[1], wrong.Chunks[0]
				if e = writeRecordsKnownInventory(io.Discard, &wrong); e == nil {
					t.Fatal("noncanonical inventory order accepted")
				}
			}
			t.Logf("actual_inventory_bytes=%d known_chunks=%d net_actual_wire=%d", ib.Len(), nst.KnownChunks, saved-int64(ib.Len()))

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

type shortNil5171 struct{}

func (shortNil5171) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return len(p) - 1, nil
}

func TestLocalKnownInventoryCLIHelper5171(t *testing.T) {
	if os.Getenv("ZS_CLI_HELPER5171") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runRecords(os.Args[i+1:])
	os.Exit(0)
}
func TestLocalKnownInventoryCLI5171(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS_ROOT5171")
	f, e := os.Open(filepath.Join(root, "owner247/zeros3.go"))
	must(e)
	body := make([]byte, 256<<10)
	_, e = io.ReadFull(f, body)
	must(e)
	must(f.Close())
	makeStore := func(dir, key string) (string, uint64) {
		s, e := OpenStore(dir)
		must(e)
		r, e := s.RecordsCreate("CLI local known fixture")
		must(e)
		x, e := s.RecordsCommit(r.ID, &RecordBatch{Expect: r.Gen, Ops: []RecordOp{{Op: "put", Key: key, Value: body}}})
		must(e)
		if _, e = s.RecordsExport(shortNil5171{}, r.ID, 0, x.Root.Gen); !errors.Is(e, io.ErrShortWrite) {
			t.Fatal("ordinary short nil writer", e)
		}
		must(s.Close())
		return r.ID, x.Root.Gen
	}
	srcdir, dstdir := t.TempDir(), t.TempDir()
	src, sg := makeStore(srcdir, "sender")
	dst, dg := makeStore(dstdir, "receiver")
	invoke := func(args ...string) ([]byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestLocalKnownInventoryCLIHelper5171$", "--"}, args...)...)
		c.Env = append(os.Environ(), "ZS_CLI_HELPER5171=1")
		return c.CombinedOutput()
	}
	path := t.TempDir()
	receipt := filepath.Join(path, "receiver.inventory")
	wire := filepath.Join(path, "export.bin")
	if b, e := invoke("inventory", dst, "-store", dstdir, "-gen", fmt.Sprint(dg), "-out", receipt); e != nil {
		t.Fatal(string(b), e)
	}
	if b, e := invoke("export", src, "-store", srcdir, "-gen", fmt.Sprint(sg), "-known-inventory", receipt, "-out", wire); e != nil {
		t.Fatal(string(b), e)
	}
	if b, e := invoke("export", src, "-endpoint", "http://127.0.0.1:1", "-known-inventory", receipt, "-out", filepath.Join(path, "must-not-create")); e == nil || !bytes.Contains(b, []byte("only for offline export")) {
		t.Fatal("online refusal", string(b), e)
	}
	if _, e = os.Stat(filepath.Join(path, "must-not-create")); !os.IsNotExist(e) {
		t.Fatal("online refusal created output", e)
	}
	if b, e := invoke("inventory", dst, "-endpoint", "http://127.0.0.1:1", "-out", filepath.Join(path, "must-not-create")); e == nil || !bytes.Contains(b, []byte("flag provided but not defined")) {
		t.Fatal("inventory must be offline", string(b), e)
	}
	s, e := OpenStore(dstdir)
	must(e)
	defer s.Close()
	f, e = os.Open(wire)
	must(e)
	res, e := s.RecordsImport(f, false)
	must(e)
	must(f.Close())
	if res.ID != src {
		t.Fatal(res)
	}
	rd, e := s.RecordsOpen(src, sg)
	must(e)
	b, ok, e := rd.Get("sender")
	must(e)
	must(rd.Close())
	if !ok || !bytes.Equal(b, body) {
		t.Fatal("offline receipt/import data")
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	t.Log("actual offline inventory/export/import CLI, online refusal before output and ordinary short-write failure exact")
}
