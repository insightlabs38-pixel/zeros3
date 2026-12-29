package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogFSVerityRun3748(t *testing.T) {
	type row struct {
		Name, Algorithm, Salt, Digest, Source, Tree, Descriptor string
		Block, Size                                             int64
	}
	var ref struct{ Rows []row }
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3499/out/result.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(raw, &ref); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	_, e = w.SyncDir("/workspace/scratch/59970b1bf780/zs-fsverity3499/source", "/", FileTreeSyncOptions{Checksum: true})
	if e != nil {
		t.Fatal(e)
	}
	root, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	for _, x := range ref.Rows {
		f, e := r.Open("/" + x.Name)
		if e != nil {
			t.Fatal(e)
		}
		g, e := fsVerityGeometryFor(x.Size, x.Block, x.Algorithm)
		if e != nil {
			t.Fatal(e)
		}
		salt, e := hex.DecodeString(x.Salt)
		if e != nil {
			t.Fatal(e)
		}
		spans, sparse, e := fsVerityFileRanges(f, g)
		if e != nil {
			t.Fatal(e)
		}
		a, b := make([]byte, g.total), make([]byte, g.total)
		wa, wb := 0, 0
		write := func(dst []byte, n *int) func([]byte, int64) error {
			return func(p []byte, off int64) error {
				if len(p) > 1<<20 || off < 0 || off+int64(len(p)) > int64(len(dst)) {
					return io.ErrShortWrite
				}
				copy(dst[off:], p)
				*n++
				return nil
			}
		}
		ar, af, ad, az, e := fsVerityBuildMappedStock3748(context.Background(), f, g, salt, write(a, &wa), spans, sparse)
		if e != nil {
			t.Fatal(e)
		}
		br, bf, bd, bz, e := fsVerityBuildMapped(context.Background(), f, g, salt, write(b, &wb), spans, sparse)
		if e != nil {
			t.Fatal(e)
		}
		ext, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-fsverity3499", x.Tree))
		if e != nil {
			t.Fatal(e)
		}
		desc, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-fsverity3499", x.Descriptor))
		if e != nil {
			t.Fatal(e)
		}
		d := g.descriptor(br, salt)
		if ar != br || af != bf || ad != bd || az != bz || !bytes.Equal(a, b) || !bytes.Equal(b, ext) || !bytes.Equal(d[:], desc) {
			t.Fatal("exact", x.Name, x.Block, x.Algorithm)
		}
		if x.Name == "sparse" && wb >= wa {
			t.Fatal("expected lower logical write calls", wa, wb, x.Block, x.Algorithm)
		}
		if !sparse && wb != wa {
			t.Fatal("dense path changed", wa, wb)
		}
		if x.Name == "sparse" {
			fail := errors.New("write boundary")
			_, _, _, _, e = fsVerityBuildMapped(context.Background(), f, g, salt, func([]byte, int64) error { return fail }, spans, sparse)
			if !errors.Is(e, fail) {
				t.Fatal("write failure", e)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, _, _, _, e = fsVerityBuildMapped(ctx, f, g, salt, func([]byte, int64) error { t.Fatal("canceled write"); return nil }, spans, sparse)
			if !errors.Is(e, context.Canceled) {
				t.Fatal("cancellation", e)
			}
		}
		t.Logf("external exact %s %s %d salt=%t sparse=%t tree=%d calls=%d/%d flat-exact", x.Name, x.Algorithm, x.Block, len(salt) > 0, sparse, g.total, wa, wb)
	}
}
