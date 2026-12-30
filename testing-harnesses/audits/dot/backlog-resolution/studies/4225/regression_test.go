package main

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeFITSGzipFamily4225(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type tile struct {
		Row                           int
		Offset, WireBytes, PixelCount int64
		WireSHA, DecodedSHA           string
	}
	type img struct {
		Name, Original, Algo, OutputSHA string
		HDU, Bitpix                     int
		TileRows                        []tile
	}
	var fs []img
	b, e := os.ReadFile("/tmp/zs-resume/studies/4186/out/result.json")
	must(e)
	must(json.Unmarshal(b, &fs))
	type file struct {
		img img
		raw []byte
	}
	type family struct {
		name  string
		files []file
	}
	var gs []family
	ix := map[string]int{}
	for _, f := range fs {
		if f.Algo != "GZIP_1" && f.Algo != "GZIP_2" {
			continue
		}
		key := fmt.Sprintf("%s-%d", f.Original, f.HDU)
		i, ok := ix[key]
		if !ok {
			i = len(gs)
			ix[key] = i
			gs = append(gs, family{name: key})
		}
		b, e := os.ReadFile(filepath.Join(os.Getenv("ZS4186_FIXTURES"), f.Name))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != f.OutputSHA {
			t.Fatal("source proof")
		}
		gs[i].files = append(gs[i].files, file{f, b})
	}
	if len(gs) != 8 {
		t.Fatal("cohorts")
	}
	alloc := func(d string) int64 {
		var n int64
		must(filepath.Walk(d, func(_ string, f os.FileInfo, e error) error {
			if e != nil {
				return e
			}
			if s, ok := f.Sys().(*syscall.Stat_t); ok {
				n += s.Blocks * 512
			}
			return nil
		}))
		return n
	}
	type ref struct {
		Path           string
		Offset, Length int64
		SHA            [32]byte
	}
	type part struct {
		Offset, Size, LiteralSize int64
		Raw                       ref
		Recipe                    []byte
		Shuffle                   int
		WireSHA                   [32]byte
	}
	type manifest struct {
		Size  int64
		SHA   [32]byte
		Parts []part
	}
	type group struct {
		path string
		b    []byte
	}
	lim := ExactGzipSourceLimits{WireBytes: 1 << 20, RecipeBytes: 4 << 20, SourceBytes: 1 << 20}
	for _, g := range gs {
		t.Run(g.name, func(t *testing.T) {
			if len(g.files) != 2 {
				t.Fatal("pair")
			}
			var groups []group
			byHash := map[[32]byte]ref{}
			byRow := map[int][32]byte{}
			man := make([]manifest, 2)
			literal := make([][]byte, 2)
			packedRecipes := make([][]byte, 2)
			for i, f := range g.files {
				width := f.img.Bitpix / 8
				ts := append([]tile(nil), f.img.TileRows...)
				sort.Slice(ts, func(a, b int) bool { return ts[a].Offset < ts[b].Offset })
				m := manifest{Size: int64(len(f.raw)), SHA: sha256.Sum256(f.raw)}
				var at int64
				for _, q := range ts {
					if q.Offset < at || q.Offset+q.WireBytes > int64(len(f.raw)) {
						t.Fatal("source tile geometry")
					}
					wire := f.raw[q.Offset : q.Offset+q.WireBytes]
					wh := sha256.Sum256(wire)
					if fmt.Sprintf("%x", wh) != q.WireSHA {
						t.Fatal("wire")
					}
					gz, e := gzip.NewReader(bytes.NewReader(wire))
					must(e)
					plain, e := io.ReadAll(gz)
					must(e)
					must(gz.Close())
					raw := plain
					shuffle := 0
					if f.img.Algo == "GZIP_2" {
						shuffle = width
						raw = make([]byte, len(plain))
						for j := int64(0); j < q.PixelCount; j++ {
							for k := 0; k < width; k++ {
								raw[j*int64(width)+int64(k)] = plain[int64(k)*q.PixelCount+j]
							}
						}
					}
					h := sha256.Sum256(raw)
					if fmt.Sprintf("%x", h) != q.DecodedSHA {
						t.Fatal("raw semantics")
					}
					if prior, ok := byRow[q.Row]; ok && prior != h {
						t.Fatal("same tile original source")
					}
					byRow[q.Row] = h
					r, ok := byHash[h]
					if !ok {
						if len(groups) == 0 || len(groups[len(groups)-1].b) > 0 && len(raw) > 65536-len(groups[len(groups)-1].b) {
							groups = append(groups, group{path: fmt.Sprintf("/raw-group-%d", len(groups))})
						}
						last := &groups[len(groups)-1]
						r = ref{last.path, int64(len(last.b)), int64(len(raw)), h}
						last.b = append(last.b, raw...)
						byHash[h] = r
					}
					sourceSHA := sha256.Sum256(plain)
					decl := CompositeByteSource{Kind: "raw", Path: fmt.Sprintf("/tile-%x", sourceSHA), Size: int64(len(plain)), SHA: sourceSHA}
					recipe, e := EncodeExactGzipSourceRecipe(ctx, bytes.NewReader(wire), int64(len(wire)), wh, decl, lim)
					must(e)
					literal[i] = append(literal[i], f.raw[at:q.Offset]...)
					m.Parts = append(m.Parts, part{q.Offset, q.WireBytes, q.Offset - at, r, recipe, shuffle, wh})
					at = q.Offset + q.WireBytes
				}
				literal[i] = append(literal[i], f.raw[at:]...)
				man[i] = m
				p, e := json.Marshal(m)
				must(e)
				var z bytes.Buffer
				zw, e := zlib.NewWriterLevel(&z, 3)
				must(e)
				_, e = zw.Write(p)
				must(e)
				must(zw.Close())
				packedRecipes[i] = z.Bytes()
			}
			for _, mode := range []string{"original-only", "recipe-new", "original-resident", "recipe-resident"} {
				d := t.TempDir()
				s, e := OpenStore(d)
				must(e)
				put := func(w interface{ Apply(*FileTreeOp) error }, path string, b []byte) {
					o := FileTreeOp{Op: "put", Path: path, Data: b}
					must(w.Apply(&o))
				}
				w, e := s.fileTreeNew()
				must(e)
				resident := mode == "original-resident" || mode == "recipe-resident"
				recipe := mode == "recipe-new" || mode == "recipe-resident"
				var before int64
				if recipe || resident {
					for _, x := range groups {
						put(w, x.path, x.b)
					}
				}
				if resident {
					root, e := w.Commit()
					must(e)
					must(w.Close())
					s.sealSegments()
					must(s.Close())
					before = alloc(d)
					s, e = OpenStore(d)
					must(e)
					w, e = s.FileTreeOpen(root.Tree, root.Gen)
					must(e)
				}
				for i, f := range g.files {
					if recipe {
						put(w, fmt.Sprintf("/recipe-%d", i), packedRecipes[i])
						put(w, fmt.Sprintf("/literal-%d", i), literal[i])
					} else {
						put(w, fmt.Sprintf("/original-%d", i), f.raw)
					}
				}
				root, e := w.Commit()
				must(e)
				must(w.Close())
				s.sealSegments()
				must(s.Close())
				after := alloc(d)
				s, e = OpenStore(d)
				must(e)
				r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				must(e)
				read := func(path string) []byte {
					f, e := r.Open(path)
					must(e)
					p, e := io.ReadAll(io.NewSectionReader(f, 0, f.Info.Size))
					must(e)
					return p
				}
				start := time.Now()
				var sourceBytes int64
				for i, f := range g.files {
					if !recipe {
						if !bytes.Equal(read(fmt.Sprintf("/original-%d", i)), f.raw) {
							t.Fatal("original")
						}
						continue
					}
					p := read(fmt.Sprintf("/recipe-%d", i))
					z, e := zlib.NewReader(bytes.NewReader(p))
					must(e)
					p, e = io.ReadAll(z)
					must(e)
					must(z.Close())
					var m manifest
					must(json.Unmarshal(p, &m))
					if m.SHA != man[i].SHA {
						t.Fatal("layout identity")
					}
					lit := read(fmt.Sprintf("/literal-%d", i))
					at := 0
					var out bytes.Buffer
					for _, x := range m.Parts {
						if x.LiteralSize > int64(len(lit)-at) {
							t.Fatal("literal extent")
						}
						out.Write(lit[at : at+int(x.LiteralSize)])
						at += int(x.LiteralSize)
						if int64(out.Len()) != x.Offset {
							t.Fatal("original offset")
						}
						f, e := r.Open(x.Raw.Path)
						must(e)
						raw := make([]byte, x.Raw.Length)
						n, e := f.ReadAt(raw, x.Raw.Offset)
						must(e)
						if int64(n) != x.Raw.Length || sha256.Sum256(raw) != x.Raw.SHA {
							t.Fatal("shared source proof")
						}
						sourceBytes += x.Raw.Length
						if x.Shuffle > 0 {
							p := make([]byte, len(raw))
							n := len(raw) / x.Shuffle
							for j := 0; j < n; j++ {
								for k := 0; k < x.Shuffle; k++ {
									p[k*n+j] = raw[j*x.Shuffle+k]
								}
							}
							raw = p
						}
						var rec ExactGzipSourceRecipe
						must(json.Unmarshal(x.Recipe, &rec))
						v := ExactGzipSourceView{source: bytes.NewReader(raw), recipe: rec}
						var wire bytes.Buffer
						k, e := v.write(ctx, &wire)
						must(e)
						if k != x.Size || sha256.Sum256(wire.Bytes()) != x.WireSHA {
							t.Fatal("exact original compressed tile")
						}
						out.Write(wire.Bytes())
					}
					out.Write(lit[at:])
					if int64(out.Len()) != m.Size || sha256.Sum256(out.Bytes()) != m.SHA || !bytes.Equal(out.Bytes(), f.raw) {
						t.Fatal("original full FITS")
					}
				}
				ns := time.Since(start).Nanoseconds()
				must(r.Close())
				v, e := s.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
				must(s.Close())
				var source, recipeBytes, litBytes int
				for _, x := range groups {
					source += len(x.b)
				}
				for i := range packedRecipes {
					recipeBytes += len(packedRecipes[i])
					litBytes += len(literal[i])
				}
				t.Logf("actual %s mode=%s groups=%d uniqueTiles=%d source=%d recipe=%d literal=%d nativeAllocatedBefore=%d after=%d marginal=%d rawSourceLogical=%d fullNS=%d", g.name, mode, len(groups), len(byHash), source, recipeBytes, litBytes, before, after, after-before, sourceBytes, ns)
			}
		})
	}
}
