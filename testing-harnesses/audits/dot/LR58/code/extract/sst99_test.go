package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type ma99Mem struct {
	m          map[[32]byte][]byte
	read, stat [][32]byte
	track      bool
	bad        int
}

var ma99LateFault = errors.New("fixture later stat error")

func (s *ma99Mem) Size(id [32]byte) (int64, error) {
	if s.track {
		s.stat = append(s.stat, id)
		if s.bad != 0 && len(s.stat) == s.bad {
			return 0, ma99LateFault
		}
	}
	b, ok := s.m[id]
	if !ok {
		return 0, io.EOF
	}
	return int64(len(b)), nil
}
func (s *ma99Mem) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	if s.track {
		s.read = append(s.read, id)
	}
	b, ok := s.m[id]
	if !ok {
		return 0, io.EOF
	}
	return bytes.NewReader(b).ReadAt(p, off)
}
func ma99Paths(t testing.TB) []string {
	var files []string
	for _, pat := range strings.Split(os.Getenv("MA99_SST"), ":") {
		a, e := filepath.Glob(pat)
		if e != nil || len(a) == 0 {
			t.Fatal(pat, e)
		}
		files = append(files, a...)
	}
	return files
}
func ma99GoRead(t testing.TB, p string) []byte {
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

type ma99SSTCase struct {
	obj    *repObject
	src    *ma99Mem
	recipe []byte
	pr     *repSSRecipe
}

func ma99SS(t testing.TB, d []byte, form repSSForm) ma99SSTCase {
	l := repStructuredSSTLimits()
	l.Hard = true
	m := map[[32]byte][]byte{}
	recipe, _, _, e := repSSEncode(bytes.NewReader(d), int64(len(d)), repSSOptions{Limits: l, Form: form, Cutter: &repSSHashCutter{Target: 4096, Max: 64 << 10}}, func(_ string, id repSSID, v []byte) error {
		if sha256.Sum256(v) != id {
			t.Fatal("emit digest")
		}
		if _, ok := m[id]; !ok {
			m[id] = bytes.Clone(v)
		}
		return nil
	})
	if e != nil {
		t.Fatal("SST native encode", form, e)
	}
	pr, e := repSSParseRecipe(recipe, l)
	if e != nil {
		t.Fatal(e)
	}
	o := &repObject{Kind: repKindSST, Size: int64(len(d)), Recipe: recipe[:len(recipe)-32*len(pr.Digests)]}
	for _, id := range pr.Digests {
		o.Members = append(o.Members, repMember{Role: repStored, SHA: id, Size: int64(len(m[id]))})
	}
	return ma99SSTCase{o, &ma99Mem{m: m}, recipe, pr}
}
func (v ma99SSTCase) c(w io.Writer) *repCall {
	return &repCall{Rep: v.obj, W: w, env: &repEnv{Src: v.src, Limits: repProdLimits}}
}

func TestMA99Adapters(t *testing.T) {
	for _, p := range ma99Paths(t) {
		d := ma99GoRead(t, p)
		for _, f := range []repSSForm{repSSFormBlocks, repSSFormUKV, repSSFormFull} {
			x := ma99SS(t, d, f)
			x.src.track = true
			var b bytes.Buffer
			if e := (repSCsstDecoder{}).Decode(x.c(&b)); e != nil || !bytes.Equal(b.Bytes(), d) {
				t.Fatal(p, f, "whole", e)
			}
			all := sha256.New()
			reads := 0
			stat := 0
			for _, lo := range []int{0, 41, 4093, len(d) / 3, len(d)/2 + 9, len(d) - 4097, len(d) - 33, len(d)} {
				n := min(4096, len(d)-lo)
				x.src.read, x.src.stat = nil, nil
				a, st, e := repSCReadSSTRange(x.c(nil), int64(lo), int64(n))
				if e != nil || !bytes.Equal(a, d[lo:lo+n]) {
					t.Fatal(p, f, lo, n, e)
				}
				reads += len(x.src.read)
				stat += len(x.src.stat)
				fmt.Fprintf(all, "%d/%d/%+v/%x/%x;", lo, n, st, sha256.Sum256(a), x.src.read)
			}
			// Reachability only validates this recipe and must not fetch CAS bytes.
			x.src.read, x.src.stat = nil, nil
			if e := (repSCsstDecoder{}).Expand(x.c(nil), func([32]byte) { t.Fatal("unexpected derived component") }); e != nil || len(x.src.read)+len(x.src.stat) != 0 {
				t.Fatal(p, f, "expand", e)
			}
			// A fault on the second metadata lookup must still be surfaced.
			x.src.bad = 2
			_, _, e := repSCReadSSTRange(x.c(nil), 0, 4096)
			if !errors.Is(e, ma99LateFault) {
				t.Fatal(p, f, "late Size", e)
			}
			x.src.bad = 0
			bad := *x.obj
			bad.Members = append([]repMember(nil), bad.Members...)
			bad.Members[0].Role = repBody
			c := x.c(nil)
			c.Rep = &bad
			if _, _, e = repSCReadSSTRange(c, 0, 1); !errors.Is(e, errRepCorrupt) {
				t.Fatal(p, f, "role check", e)
			}
			bad = *x.obj
			bad.Size++
			c = x.c(nil)
			c.Rep = &bad
			if _, _, e = repSCReadSSTRange(c, 0, 1); !errors.Is(e, errRepCorrupt) {
				t.Fatal(p, f, "size check", e)
			}
			t.Logf("sst %s form=%d blocks=%d members=%d metadata=%d wire=%x reads=%d stat=%d exact=%x", filepath.Base(p), f, len(x.pr.Blocks), len(x.obj.Members), len(x.obj.Recipe), sha256.Sum256(x.recipe), reads, stat, all.Sum(nil))
		}
	}
}
func TestMA99StoreProof(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	s.rep.hardCodecs.Store(true)
	f := ma99Paths(t)
	var specs []struct {
		k    repKind
		path string
	}
	for _, p := range f {
		if strings.Contains(p, "tiny-snappy") || strings.Contains(p, "go-snappy-1") {
			specs = append(specs, struct {
				k    repKind
				path string
			}{repKindSST, p})
		}
	}
	specs = append(specs, struct {
		k    repKind
		path string
	}{repKindParquet, os.Getenv("MA99_PARQUET")})
	for _, v := range specs {
		d := ma99GoRead(t, v.path)
		b := s.newRepBuilder(int64(len(d)), s.repDescLookup, nil)
		o, e := b.encodeStructured(bytes.NewReader(d), int64(len(d)), v.k)
		if e != nil {
			b.close()
			t.Fatal(v.path, e)
		}
		ids := make([][32]byte, len(o.Members))
		for i, m := range o.Members {
			ids[i] = m.SHA
		}
		id, e := b.finishRep(o)
		if e != nil {
			b.close()
			t.Fatal(v.path, e)
		}
		if e = b.flush(); e != nil {
			b.close()
			t.Fatal(v.path, e)
		}
		if e = b.proof(id, int64(len(d)), sha256.Sum256(d)); e != nil {
			b.close()
			t.Fatal(v.path, e)
		}
		reach, e := b.env.reachable(id)
		if e != nil {
			t.Fatal(v.path, e)
		}
		for i := range b.written {
			if _, ok := reach.Role[i]; !ok {
				t.Fatal("unreachable persisted chunk", i)
			}
		}
		t.Logf("store %s root=%x recipe=%x members=%d chunks=%d", filepath.Base(v.path), id, sha256.Sum256(o.Recipe), len(ids), len(b.written))
		b.close()
	}
}
func BenchmarkMA99Ranges(b *testing.B) {
	for _, p := range ma99Paths(b) {
		if !strings.Contains(p, "tiny-snappy") && !strings.Contains(p, "go-snappy-1") && !strings.Contains(p, "wide-none") {
			continue
		}
		d := ma99GoRead(b, p)
		x := ma99SS(b, d, repSSFormUKV)
		for _, it := range []struct {
			k      string
			off, n int
		}{{"head4k", 0, 4096}, {"middle4k", len(d)/2 + 5, 4096}, {"tail4k", len(d) - 4096, 4096}, {"prefix8", 0, 8}, {"full", 0, len(d)}} {
			b.Run(filepath.Base(p)+"/"+it.k, func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					out, _, e := repSCReadSSTRange(x.c(nil), int64(it.off), int64(it.n))
					if e != nil || len(out) != it.n {
						b.Fatal(e, len(out))
					}
				}
			})
		}
	}
}
