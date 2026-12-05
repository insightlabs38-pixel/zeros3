package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
	"time"
)

// Build aliases from already authenticated immutable chunk references.
// Same phase is essential: avoid rounding two differently aligned chunks
// into aliases. Only full pages inside one chunk can be certified here.
func lr45ChunkAliases(refs []chunkRef, size, step int64) []dwDcoreWAlias {
	if step <= 0 || len(refs) < 2 || len(refs) > 1<<16 {
		return nil
	}
	type key struct {
		hash        string
		size, phase int64
	}
	first := make(map[key]int64)
	var at int64
	var aliases []dwDcoreWAlias
	for _, c := range refs {
		if c.Length <= 0 || at > size-c.Length {
			return nil
		}
		from := (at + step - 1) / step
		end := (at + c.Length) / step
		if end > from {
			if _, e := decodeHexSHA256(c.SHA256); e != nil {
				return nil
			}
			k := key{c.SHA256, c.Length, at % step}
			if prior, ok := first[k]; ok {
				aliases = append(aliases, dwDcoreWAlias{from, end, (prior + step - 1) / step})
			} else {
				first[k] = at
			}
		}
		at += c.Length
	}
	if at != size {
		return nil
	}
	return aliases
}

func lr45SelectedAliases(refs []chunkRef, size, step int64) []dwDcoreWAlias {
	if os.Getenv("LR45_CROSS") == "1" {
		return lr45CrossChunkAliases(refs, size, step)
	}
	return lr45ChunkAliases(refs, size, step)
}

func lr45Refs(raw []byte, fixed int) []chunkRef {
	var r []chunkRef
	add := func(p []byte) {
		r = append(r, chunkRef{SHA256: fmt.Sprintf("%x", sha256.Sum256(p)), Length: int64(len(p))})
	}
	if fixed != 0 {
		for off := 0; off < len(raw); off += fixed {
			add(raw[off:min(off+fixed, len(raw))])
		}
		return r
	}
	c := newCDCChunker(bytes.NewReader(raw))
	defer c.release()
	for {
		p, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		add(p)
	}
	return r
}

type lr45Provider struct {
	*m73Meter
	refs            []chunkRef
	size            int64
	prep            time.Duration
	covered, nalias int
}

func (a *lr45Provider) windowPageAliases(step int64) []dwDcoreWAlias {
	s := time.Now()
	r := lr45SelectedAliases(a.refs, a.size, step)
	a.prep = time.Since(s)
	a.nalias = len(r)
	for _, z := range r {
		a.covered += int(z.end - z.start)
	}
	return r
}

func TestLR45AuthAliases(t *testing.T) {
	for _, shape := range []string{"amplified", "perfect", "random-sparse", "gofmt", "source", "tar", "lua-versions"} {
		var base, target []byte
		if shape == "lua-versions" {
			var e error
			base, e = os.ReadFile(os.Getenv("LR45_LUA_BASE"))
			m73OK(t, e)
			target, e = os.ReadFile(os.Getenv("LR45_LUA_TARGET"))
			m73OK(t, e)
		} else {
			base, target = lr45Input(shape)
		}
		digest := sha256.Sum256(base)
		const fixedSize = 1 << 20
		for _, fixed := range []int{fixedSize, 0} {
			// The fixed-chunk lane is an ideal alignment ceiling, not a
			// representation produced by the ordinary chunker.
			refs := lr45Refs(base, fixed)
			for _, cfg := range [][3]int{{1, 64, 0}, {1, 64, 16}, {2, 16, 16}} {
				name := fmt.Sprintf("%s/fixed=%d/w=%d/page=%d/loc=%d", shape, fixed, cfg[0], cfg[1], cfg[2])
				t.Run(name, func(t *testing.T) {
					w := authWParams(cfg[0], int64(len(base)))
					w.PageSize, w.Locality = cfg[1]<<10, cfg[2]
					w.Coded, w.Resid, w.Demote = true, true, true
					src := bytes.NewReader(base)
					idx, e := dwDcoreBuildWIndex(src, int64(len(base)), w.Anchor, w.Workers, &digest)
					m73OK(t, e)
					refsAlias := lr45SelectedAliases(refs, int64(len(base)), int64(w.PageSize))
					// Check every emitted alias against original bytes, independently and once.
					for _, a := range refsAlias {
						width := int64(w.PageSize)
						n := (a.end - a.start) * width
						if !bytes.Equal(base[a.start*width:a.start*width+n], base[a.canonical*width:a.canonical*width+n]) {
							t.Fatal("alias not exactly equal")
						}
					}
					have := fmt.Sprintf("%x", sha256.Sum256(target))
					var reference [32]byte
					for _, use := range []bool{false, true} {
						meter := &m73Meter{ReaderAt: src}
						provider := &lr45Provider{m73Meter: meter, refs: refs, size: int64(len(base))}
						var r io.ReaderAt = meter
						if use {
							r = provider
						}
						var rec bytes.Buffer
						start := time.Now()
						st, e := dwDcoreWEncode(&rec, bytes.NewReader(target), int64(len(target)), r, int64(len(base)), idx, w)
						m73OK(t, e)
						elapsed := time.Since(start)
						h := sha256.Sum256(rec.Bytes())
						if !use {
							reference = h
						} else if h != reference {
							t.Fatal("alias changed encoded bytes")
						}
						wr, e := dwDcoreOpenWRecord(bytes.NewReader(rec.Bytes()), int64(rec.Len()))
						m73OK(t, e)
						decoded := sha256.New()
						_, e = wr.Decode(decoded, src, w)
						m73OK(t, e)
						if fmt.Sprintf("%x", decoded.Sum(nil)) != have {
							t.Fatal("bad exact output")
						}
						m73Log(t, map[string]any{"cell": name, "alias": use, "refs": len(refs), "record_B": st.RecordBytes, "record_sha": fmt.Sprintf("%x", h), "prep_ns": provider.prep.Nanoseconds(), "encode_ns": elapsed.Nanoseconds(), "input_B": meter.n.Load(), "input_calls": meter.c.Load(), "alias_rows": provider.nalias, "alias_pages": provider.covered})
					}
				})
			}
		}
	}
}
