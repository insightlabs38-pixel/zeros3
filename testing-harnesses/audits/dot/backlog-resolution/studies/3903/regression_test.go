package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeProofTransport3903(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var files []struct {
		Name, Path, SHA string
		Size            int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3903/inputs.json")
	must(e)
	must(json.Unmarshal(b, &files))
	if len(files) != 4 {
		t.Fatal("source corpus")
	}
	src := map[string][]byte{}
	dir := t.TempDir()
	for _, x := range files {
		b, e := os.ReadFile(x.Path)
		must(e)
		if len(b) < x.Size {
			t.Fatal("source prefix")
		}
		b = b[:x.Size]
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("source SHA")
		}
		src[x.Name] = b
		must(os.WriteFile(filepath.Join(dir, x.Name), b, 0600))
	}
	// Deterministic high-entropy raw transport control, not a real-source claim.
	entropy := make([]byte, 256<<10)
	for i := 0; i < len(entropy); i += 32 {
		var seed [8]byte
		binary.LittleEndian.PutUint64(seed[:], uint64(i))
		h := sha256.Sum256(seed[:])
		copy(entropy[i:], h[:])
	}
	src["entropy-control"] = entropy
	must(os.WriteFile(filepath.Join(dir, "entropy-control"), entropy, 0600))
	tiny := []byte("owned local proof control")
	src["tiny"] = tiny
	must(os.WriteFile(filepath.Join(dir, "tiny"), tiny, 0600))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir(dir, "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(os.RemoveAll(dir))
	type frame struct {
		name      string
		q         []FileTreeProofRange
		raw, wire []byte
		output    int64
	}
	var frames []frame
	for _, name := range []string{"owner.go", "go-elf.bin", "actual.xz", "actual.parquet", "entropy-control", "tiny"} {
		n := int64(len(src[name]))
		for _, q := range []FileTreeProofRange{{"/" + name, 0, 4096}, {"/" + name, n / 2, 4096}, {"/" + name, 0, n}, {"/" + name, max(0, n-512), 1024}} {
			raw, e := s.FileTreeRangeProof(root.Tree, root.Gen, []FileTreeProofRange{q}, 32<<20, q.Len)
			must(e)
			start := time.Now()
			wire, e := EncodeRangeProofTransport(raw, 32<<20, int64(len(raw)))
			must(e)
			encode := time.Since(start)
			start = time.Now()
			got, e := DecodeRangeProofTransport(wire, int64(len(wire)), int64(len(raw)))
			must(e)
			decode := time.Since(start)
			if !bytes.Equal(raw, got) {
				t.Fatal("exact expanded native wire")
			}
			exact, e := EncodeRangeProofTransport(raw, int64(len(wire)), int64(len(raw)))
			must(e)
			if !bytes.Equal(wire, exact) {
				t.Fatal("exact wire budget canonical")
			}
			if _, e = EncodeRangeProofTransport(raw, int64(len(wire))-1, int64(len(raw))); e == nil {
				t.Fatal("encoder wire cap")
			}
			if _, e = DecodeRangeProofTransport(wire, int64(len(wire)), int64(len(raw))-1); e == nil {
				t.Fatal("expanded cap")
			}
			if _, e = DecodeRangeProofTransport(wire, int64(len(wire))-1, int64(len(raw))); e == nil {
				t.Fatal("wire cap")
			}
			bad := bytes.Clone(wire)
			bad[len(bad)-1] ^= 1
			if _, e = DecodeRangeProofTransport(bad, int64(len(bad)), int64(len(raw))); e == nil {
				t.Fatal("tampered transport")
			}
			trailing := append(bytes.Clone(wire), 0)
			if _, e = DecodeRangeProofTransport(trailing, int64(len(trailing)), int64(len(raw))); e == nil {
				t.Fatal("trailing stream")
			}
			if _, e = DecodeRangeProofTransport(wire[:len(wire)-1], int64(len(wire)), int64(len(raw))); e == nil {
				t.Fatal("truncated stream")
			}
			frames = append(frames, frame{name, []FileTreeProofRange{q}, raw, wire, q.Len})
			t.Logf("actual %s offset=%d length=%d rawNative=%d wrapped=%d mode=%d encode=%s decode=%s", name, q.Off, q.Len, len(raw), len(wire), wire[8], encode, decode)
		}
	}
	// Raw fallback is deterministic for high entropy, irrespective of native map overlap.
	raw, e := EncodeRangeProofTransport(entropy, int64(len(entropy)+rangeProofTransportHeader), int64(len(entropy)))
	must(e)
	if raw[8] != 0 || len(raw) != len(entropy)+rangeProofTransportHeader {
		t.Fatal("high entropy raw fallback")
	}
	out, e := DecodeRangeProofTransport(raw, int64(len(raw)), int64(len(entropy)))
	must(e)
	if !bytes.Equal(out, entropy) {
		t.Fatal("raw fallback")
	}
	empty, e := EncodeRangeProofTransport(nil, rangeProofTransportHeader, 0)
	must(e)
	out, e = DecodeRangeProofTransport(empty, rangeProofTransportHeader, 0)
	must(e)
	if len(out) != 0 {
		t.Fatal("empty transport")
	}
	must(s.FileTreeDelete(root.Tree))
	for _, f := range frames {
		raw, e := DecodeRangeProofTransport(f.wire, int64(len(f.wire)), int64(len(f.raw)))
		must(e)
		got, e := VerifyFileTreeRangeProof(root.Tree, root.Gen, root.commit, f.q, raw, int64(len(f.raw)), f.output)
		must(e)
		q := f.q[0]
		data := src[f.name]
		want := data[q.Off:min(int64(len(data)), q.Off+q.Len)]
		if len(got) != 1 || !got[0].Found || !bytes.Equal(got[0].Data, want) {
			t.Fatal("offline exact original selected bytes")
		}
	}
	t.Logf("actual native source-retired wrapped proofs=%d", len(frames))
}
