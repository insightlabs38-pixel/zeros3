package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type clrTile2040 struct {
	base, overlay [32]byte
	n             int
}

func overlay2040(mask, body []byte) []byte {
	var out []byte
	prev := 0
	for i := 0; i < len(body); {
		if mask[i] == body[i] {
			i++
			continue
		}
		start := i
		for i < len(body) && mask[i] != body[i] {
			i++
		}
		out = binary.AppendUvarint(out, uint64(start-prev))
		out = binary.AppendUvarint(out, uint64(i-start))
		out = append(out, body[start:i]...)
		prev = i
	}
	return out
}
func applyOverlay2040(mask, patch []byte) ([]byte, error) {
	b := bytes.Clone(mask)
	pos := 0
	for len(patch) > 0 {
		gap, k := binary.Uvarint(patch)
		if k <= 0 || gap > uint64(len(b)-pos) {
			return nil, fmt.Errorf("overlay gap")
		}
		patch = patch[k:]
		pos += int(gap)
		n, k := binary.Uvarint(patch)
		if k <= 0 || n == 0 || n > uint64(len(b)-pos) || n > uint64(len(patch)-k) {
			return nil, fmt.Errorf("overlay length")
		}
		patch = patch[k:]
		copy(b[pos:pos+int(n)], patch[:int(n)])
		patch = patch[int(n):]
		pos += int(n)
	}
	return b, nil
}
func TestBacklogCLRPhysicalMaskOverlay2040(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		Name, Group, SHA256 string
		Bytes               int
	}
	root := "/tmp/zs-resume/studies/2022"
	raw, e := os.ReadFile(filepath.Join(root, "data", "manifest.json"))
	must(e)
	must(json.Unmarshal(raw, &m))
	if len(m) != 6 {
		t.Fatal("six official input releases")
	}
	type version struct {
		body, mask, meta []byte
		comps            [][]byte
	}
	families := map[string][]version{}
	for _, x := range m {
		body, e := os.ReadFile(filepath.Join(root, "data", x.Name+".dll"))
		must(e)
		if len(body) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != x.SHA256 {
			t.Fatal("source identity")
		}
		f, e := repCLParse(bytes.NewReader(body), int64(len(body)), repCLLimits{})
		must(e)
		var comps [][]byte
		r, e := repCLEncodeAt(f, bytes.NewReader(body), repCLStreamConfig{Auto: 12, TempDir: t.TempDir(), Cut: func(r io.ReaderAt, s []repIXSec) ([]int, error) { return repMCUnitCutAt(r, s, 4096) }, Emit: func(b []byte) error { comps = append(comps, bytes.Clone(b)); return nil }})
		must(e)
		restored, e := repCLDecode(r.Meta, comps)
		must(e)
		if !bytes.Equal(restored, body) {
			t.Fatal("exact original native")
		}
		mask, e := repCLMasked2040(r.Meta, len(comps), func(i int) ([]byte, error) { return comps[i], nil })
		must(e)
		if len(mask) != len(body) {
			t.Fatal("physical masked length")
		}
		families[x.Group] = append(families[x.Group], version{body, mask, r.Meta, comps})
	}
	var keys []string
	for k := range families {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		vs := families[k]
		if len(vs) != 3 {
			t.Fatal("adjacent history")
		}
		for _, arm := range []struct {
			name   string
			tile   int
			masked bool
		}{{"native", 0, false}, {"raw4k", 4096, false}, {"raw8k", 8192, false}, {"raw16k", 16384, false}, {"mask4k", 4096, true}, {"mask8k", 8192, true}, {"mask16k", 16384, true}} {
			t.Run(k+"/"+arm.name, func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				seen := map[[32]byte]bool{}
				var cumulative int64
				for vi, v := range vs {
					data := map[[32]byte][]byte{}
					var order [][32]byte
					var reused, newLogical, overlayBytes int64
					add := func(b []byte) [32]byte {
						id := sha256.Sum256(b)
						if seen[id] {
							reused += int64(len(b))
						} else {
							seen[id] = true
							order = append(order, id)
							data[id] = bytes.Clone(b)
							newLogical += int64(len(b))
						}
						return id
					}
					var dir []byte
					var tiles []clrTile2040
					var comps [][32]byte
					var meta [32]byte
					if arm.tile == 0 {
						meta = add(v.meta)
						dir = append(dir, meta[:]...)
						for _, b := range v.comps {
							id := add(b)
							comps = append(comps, id)
							dir = append(dir, id[:]...)
						}
					} else {
						dir = binary.AppendUvarint(dir, uint64(len(v.body)))
						dir = binary.AppendUvarint(dir, uint64(arm.tile))
						for lo := 0; lo < len(v.body); lo += arm.tile {
							hi := min(lo+arm.tile, len(v.body))
							b := v.body[lo:hi]
							q := clrTile2040{n: len(b)}
							if arm.masked {
								p := overlay2040(v.mask[lo:hi], b)
								q.base = add(v.mask[lo:hi])
								overlayBytes += int64(len(p))
								if len(p) > 0 {
									q.overlay = add(p)
								}
								dir = append(dir, q.base[:]...)
								if len(p) == 0 {
									dir = append(dir, 0)
								} else {
									dir = append(dir, 1)
									dir = append(dir, q.overlay[:]...)
								}
							} else {
								q.base = add(b)
								dir = append(dir, q.base[:]...)
							}
							tiles = append(tiles, q)
						}
					}
					did := add(dir)
					batch := make([]compactCandidate, len(order))
					for i, id := range order {
						batch[i] = compactCandidate{sum: id, size: int64(len(data[id]))}
					}
					var written int64
					if len(batch) > 0 {
						path, entries, e := s.stagePack(tierHot, batch, func(id [32]byte) ([]byte, error) {
							b, ok := data[id]
							if !ok {
								return nil, io.ErrUnexpectedEOF
							}
							return b, nil
						}, nil, newCompressor(true))
						must(e)
						f, e := os.Stat(path)
						must(e)
						written = f.Size()
						_, e = s.publishPack(tierHot, path, entries)
						must(e)
					}
					cumulative += written
					get := func(id [32]byte) ([]byte, error) {
						b, e := s.casRead(id)
						if e != nil {
							return nil, e
						}
						if sha256.Sum256(b) != id {
							return nil, fmt.Errorf("native persisted object identity")
						}
						return b, nil
					}
					actual, e := get(did)
					must(e)
					if !bytes.Equal(actual, dir) {
						t.Fatal("directory identity")
					}
					var readDecoded int64
					var restore []byte
					if arm.tile == 0 {
						b, e := get(meta)
						must(e)
						readDecoded += int64(len(b))
						restore, e = repCLDecodeFrom(b, len(comps), func(i int) ([]byte, error) { b, e := get(comps[i]); readDecoded += int64(len(b)); return b, e })
						must(e)
					} else {
						getTile := func(q clrTile2040) ([]byte, error) {
							base, e := get(q.base)
							if e != nil {
								return nil, e
							}
							readDecoded += int64(len(base))
							if len(base) != q.n {
								return nil, fmt.Errorf("tile length")
							}
							if q.overlay == ([32]byte{}) {
								return base, nil
							}
							p, e := get(q.overlay)
							if e != nil {
								return nil, e
							}
							readDecoded += int64(len(p))
							return applyOverlay2040(base, p)
						}
						for _, q := range tiles {
							b, e := getTile(q)
							must(e)
							restore = append(restore, b...)
						}
						if !bytes.Equal(restore, v.body) {
							t.Fatal("complete masked overlay exact")
						}
						t.Logf("family=%s mode=%s version=%d full-decoded=%d", k, arm.name, vi, readDecoded)
						var isolated int64
						for i := 0; i < 64; i++ {
							lo := (i*107321 + 37) % (len(v.body) - 4096)
							hi := lo + 4096
							readDecoded = 0
							var out []byte
							for q := lo / arm.tile; q <= (hi-1)/arm.tile; q++ {
								b, e := getTile(tiles[q])
								must(e)
								a := max(lo-q*arm.tile, 0)
								z := min(hi-q*arm.tile, len(b))
								out = append(out, b[a:z]...)
							}
							if !bytes.Equal(out, v.body[lo:hi]) {
								t.Fatal("isolated range exact")
							}
							isolated += readDecoded
						}
						t.Logf("family=%s mode=%s version=%d sampled64-isolated-decoded=%d logical=%d", k, arm.name, vi, isolated, 64*4096)
					}
					if arm.tile == 0 {
						t.Logf("family=%s mode=%s version=%d full-decoded=%d", k, arm.name, vi, readDecoded)
					}
					if !bytes.Equal(restore, v.body) {
						t.Fatal("full exact native restored")
					}
					t.Logf("family=%s mode=%s version=%d body=%d packed=%d cumulative=%d reusedLogical=%d newLogical=%d overlay=%d directory=%d", k, arm.name, vi, len(v.body), written, cumulative, reused, newLogical, overlayBytes, len(dir))
				}
			})
		}
	}
	if _, e := applyOverlay2040([]byte{1, 2}, []byte{3, 1, 5}); e == nil {
		t.Fatal("invalid overlay admitted")
	}
}
func repCLMasked2040(meta []byte, count int, get func(int) ([]byte, error)) ([]byte, error) {
	if len(meta) > 16<<20 || count < 0 || count > 1<<16 || get == nil {
		return nil, repCLlimit("representation metadata/groups")
	}
	if len(meta) < len(repCLrepMagic)+3 || string(meta[:4]) != repCLrepMagic {
		return nil, repCLbad("representation header")
	}
	k0, auto := int(meta[4]), int(meta[5])
	if k0 < 1 || k0 > 4 || auto > 100 {
		return nil, repCLbad("K0 %d auto %d", k0, auto)
	}
	p := meta[6:]
	rd := func() (uint64, error) {
		v, n := binary.Uvarint(p)
		if n <= 0 {
			return 0, repCLbad("meta header")
		}
		p = p[n:]
		return v, nil
	}
	size, err := rd()
	if err != nil {
		return nil, err
	}
	if size > 32<<20 {
		return nil, repCLlimit("representation output size")
	}
	nreg, err := rd()
	if err != nil {
		return nil, err
	}
	if nreg > 16 || size > 1<<31 {
		return nil, repCLbad("meta header")
	}
	regs := make([]repCLRegion, nreg)
	var exc int64
	for i := range regs {
		o, err := rd()
		if err != nil {
			return nil, err
		}
		l, err := rd()
		if err != nil {
			return nil, err
		}
		if o > size || l > size-o || (i > 0 && int64(o) < regs[i-1].End()) {
			return nil, repCLbad("meta region")
		}
		regs[i] = repCLRegion{int64(o), int64(l)}
		exc += int64(l)
	}
	if int64(len(p)) != exc {
		return nil, repCLbad("meta carries %d region bytes, expected %d", len(p), exc)
	}
	// Preflight payload geometry and exact stream capacity without retaining groups.
	var expectedStreams [repCLNumStreams]int
	var checkedPayload, checkedBytes int64
	for i := 0; i < count; i++ {
		component, err := get(i)
		if err != nil {
			return nil, err
		}
		if len(component) > 16<<20 || int64(len(component)) > (128<<20)-checkedBytes {
			return nil, repCLlimit("component bytes")
		}
		checkedBytes += int64(len(component))
		payload, streams, err := repIXSplitComp(component, repCLNumStreams)
		if err != nil {
			return nil, repCLidxErr(err)
		}
		checkedPayload += int64(len(payload))
		for k, b := range streams {
			expectedStreams[k] += len(b)
		}
	}
	if checkedPayload != int64(size)-exc {
		return nil, repCLbad("payload is %d bytes, the header describes %d", checkedPayload, int64(size)-exc)
	}
	buf := make([]byte, size)
	var in [repCLNumStreams][]byte
	for k, n := range expectedStreams {
		in[k] = make([]byte, 0, n)
	}
	tilePos, region, within := int64(0), 0, 0
	var plen, totalComp int64
	for i := 0; i < count; i++ {
		component, err := get(i)
		if err != nil {
			return nil, err
		}
		if len(component) > 16<<20 || int64(len(component)) > (128<<20)-totalComp {
			return nil, repCLlimit("component bytes")
		}
		totalComp += int64(len(component))
		part, streams, err := repIXSplitComp(component, repCLNumStreams)
		if err != nil {
			return nil, repCLidxErr(err)
		}
		plen += int64(len(part))
		if plen > int64(size)-exc {
			return nil, repCLbad("excess component payload")
		}
		for len(part) > 0 {
			if region < len(regs) && tilePos == regs[region].Off {
				r := regs[region]
				copy(buf[r.Off:r.End()], p[within:within+int(r.Len)])
				within += int(r.Len)
				tilePos = r.End()
				region++
				continue
			}
			end := int64(size)
			if region < len(regs) {
				end = regs[region].Off
			}
			n := int64(len(part))
			if n > end-tilePos {
				n = end - tilePos
			}
			if n <= 0 {
				return nil, repCLbad("payload/header tiling")
			}
			copy(buf[tilePos:tilePos+n], part[:n])
			part = part[n:]
			tilePos += n
		}
		for k := range streams {
			if len(streams[k]) > expectedStreams[k]-len(in[k]) {
				return nil, repCLbad("component streams changed")
			}
			in[k] = append(in[k], streams[k]...)
		}
	}
	if plen != int64(size)-exc {
		return nil, repCLbad("payload is %d bytes, the header describes %d", plen, int64(size)-exc)
	}
	for region < len(regs) && tilePos == regs[region].Off {
		r := regs[region]
		copy(buf[r.Off:r.End()], p[within:within+int(r.Len)])
		within += int(r.Len)
		tilePos = r.End()
		region++
	}
	for k, n := range expectedStreams {
		if len(in[k]) != n {
			return nil, repCLbad("component streams changed")
		}
	}
	if tilePos != int64(size) || region != len(regs) || within != len(p) {
		return nil, repCLbad("payload/header tiling")
	}
	return buf, nil
}
