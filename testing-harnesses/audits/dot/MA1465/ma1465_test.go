package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

type ma1465Item struct {
	b    []byte
	path string
}

func ma1465Load(t *testing.T, name string) []ma1465Item {
	dir := os.Getenv("MA1465_WORKSPACE")
	values := map[string][2]string{
		"libpng":  {"lr442/inputs/libpng-1.6.51.tar.gz", "b1872484c1c5c70acc79cbb15fb366df954fa8d5dacbe7f729d858902d17933c"},
		"pingora": {"lr442/inputs/pingora-0.6.0.tar.gz", "4e4741e5781d36526f97f65595db05db382368f56b90783e8d40a38a3ab54726"},
	}
	p := values[name]
	b, e := os.ReadFile(filepath.Join(dir, p[0]))
	mustOK(t, e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != p[1] {
		t.Fatal("input pin differs")
	}
	z, e := gzip.NewReader(bytes.NewReader(b))
	mustOK(t, e)
	defer z.Close()
	r := tar.NewReader(z)
	var out []ma1465Item
	for {
		f, e := r.Next()
		if e == io.EOF {
			break
		}
		mustOK(t, e)
		if !f.FileInfo().Mode().IsRegular() || f.Size < 16 || f.Size > 16<<10 {
			continue
		}
		d, e := io.ReadAll(r)
		mustOK(t, e)
		out = append(out, ma1465Item{d, f.Name})
	}
	if len(out) < 192 {
		t.Fatal("not enough original release members", name, len(out))
	}
	return out
}

func TestMA1465RealHotPackMetadataMix(t *testing.T) {
	for _, name := range []string{"libpng", "pingora"} {
		data := ma1465Load(t, name)
		for _, sealEvery := range []int{24, 64, 128} {
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("source"))
			manifest := map[[32]byte]bool{}
			var train []manifestV1
			const n = 192
			for i := 0; i < n; i++ {
				v := data[i*len(data)/n]
				k := fmt.Sprintf("member-%04d", i)
				meta := map[string]string{"archive-family": name, "source-kind": "public-release",
					"member-extension": filepath.Ext(v.path), "member-parent": filepath.Dir(v.path)}
				_, e = s.PutObject("source", k, v.b, "application/octet-stream", meta)
				mustOK(t, e)
				raw := df71ManifestBytes(t, s, "source", k)
				if !bytes.HasPrefix(raw, []byte(manifestCompactMagic)) {
					t.Fatal("decoded other than compact format")
				}
				manifest[sha256.Sum256(raw)] = true
				if i < 48 {
					m, e := decodeBinaryManifest(raw)
					mustOK(t, e)
					train = append(train, m)
				}
				if (i+1)%sealEvery == 0 {
					s.sealSegments()
				}
			}
			s.sealSegments()
			var ctx []byte
			for _, a := range lr501Table(train) {
				ctx = append(bytes.Clone(a), ctx...)
			}
			if len(ctx) == 0 {
				t.Fatal("no literal sample")
			}
			st := s.packSnap()
			for pi, p := range st.packs {
				_, es, e := loadPackFile(p.path)
				mustOK(t, e)
				var total, manBytes int
				mans, n := 0, 0
				inputs := map[[32]byte][]byte{}
				var cs []compactCandidate
				var h packHandles
				for _, x := range es {
					if isPackDict(x.codec) {
						continue
					}
					n++
					total += int(x.logical)
					if manifest[x.sha] {
						mans++
						manBytes += int(x.logical)
					}
					loc := packLoc{pack: int32(pi), tier: p.tier, codec: x.codec, logical: x.logical, stored: x.stored, off: x.off}
					b, e := st.readPackedH(x.sha, loc, &h)
					mustOK(t, e)
					inputs[x.sha] = b
					cs = append(cs, compactCandidate{sum: x.sha, size: int64(len(b))})
				}
				h.close()
				eligible := n <= 128 && mans*2 >= n
				t.Logf("MA1465 shape family=%s seal=%d pack=%d records=%d manifests=%d logical=%d meta=%d eligible=%t", name, sealEvery, pi, n, mans, total, manBytes, eligible)
				if !eligible || n < smallContextMinRecords {
					continue
				}
				read := func(h [32]byte) ([]byte, error) {
					v := inputs[h]
					if v == nil {
						return nil, errors.New("unknown native record")
					}
					return v, nil
				}
				var vals [2]struct {
					size, blocks, ns int64
					presets          int
				}
				for arm := range vals {
					c := newBlockCompressor(true, 0)
					if arm == 1 {
						c.prefix = ctx
					}
					start := time.Now()
					path, es, e := s.stagePack(tierHot, cs, read, func(_ compactCandidate, e error) error { return e }, c)
					vals[arm].ns = time.Since(start).Nanoseconds()
					mustOK(t, e)
					proof, rows, e := verifyPackFile(path)
					mustOK(t, e)
					if len(rows) != len(es) {
						t.Fatal("incomplete pack verification")
					}
					ordinary := 0
					for _, r := range rows {
						if r.codec == packCodecPreset {
							vals[arm].presets++
						}
						if !isPackDict(r.codec) {
							if len(inputs[r.sha]) != int(r.logical) {
								t.Fatal("missing verified record")
							}
							ordinary++
						}
					}
					if ordinary != n {
						t.Fatal("pack changed original record count")
					}
					fs, e := os.Stat(path)
					mustOK(t, e)
					st, ok := fs.Sys().(*syscall.Stat_t)
					if !ok {
						t.Fatal("missing physical block stats")
					}
					vals[arm].size, vals[arm].blocks = proof.size, st.Blocks*512
					mustOK(t, os.Remove(path))
				}
				t.Logf("MA1465 priced family=%s seal=%d pack=%d n=%d stock=%d literal=%d stock_blocks=%d literal_blocks=%d stock_preset=%d literal_preset=%d stock_ns=%d literal_ns=%d",
					name, sealEvery, pi, n, vals[0].size, vals[1].size, vals[0].blocks, vals[1].blocks, vals[0].presets, vals[1].presets, vals[0].ns, vals[1].ns)
			}
			mustOK(t, s.Close())
			again, e := OpenStore(root)
			mustOK(t, e)
			for _, i := range []int{0, 64, n - 1} {
				_, b, e := again.GetObject("source", fmt.Sprintf("member-%04d", i))
				mustOK(t, e)
				if !bytes.Equal(b, data[i*len(data)/n].b) {
					t.Fatal("reopen data differs")
				}
			}
			mustOK(t, again.Close())
		}
	}
}
