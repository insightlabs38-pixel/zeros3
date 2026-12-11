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

type ma1466Item struct {
	b    []byte
	path string
}

func ma1466Load(t *testing.T, name string) []ma1466Item {
	dir := os.Getenv("MA1466_WORKSPACE")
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
	var out []ma1466Item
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
		out = append(out, ma1466Item{d, f.Name})
	}
	if len(out) < 192 {
		t.Fatal("not enough original release members", name, len(out))
	}
	return out
}

func TestMA1466GuardedLiteralContext(t *testing.T) {
	for _, name := range []string{"libpng", "pingora"} {
		data := ma1466Load(t, name)
		for mi, shape := range []string{"aligned", "rotated", "shifted"} {
			sealEvery := 64
			_ = mi
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("source"))
			manifest := map[[32]byte]bool{}
			var train []manifestV1
			training := map[[32]byte]bool{}
			const n = 192
			for i := 0; i < n; i++ {
				v := data[i*len(data)/n]
				k := fmt.Sprintf("member-%04d", i)
				meta := map[string]string{"archive-family": name, "source-kind": "public-release",
					"member-extension": filepath.Ext(v.path), "member-parent": filepath.Dir(v.path)}
				if i >= 48 {
					if shape == "rotated" {
						meta["member-parent"] = fmt.Sprintf("rotated-parent-%d", i%11)
					}
					if shape == "shifted" {
						meta = map[string]string{"mirror-location": fmt.Sprintf("mirror-%d", i%7), "capture-window": fmt.Sprintf("generation-%d", i), "content-container": "relocated-source-snapshot"}
					}
				}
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
					training[sha256.Sum256(raw)] = true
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
				overlap := false
				inputs := map[[32]byte][]byte{}
				var cs []compactCandidate
				var h packHandles
				for _, x := range es {
					if isPackDict(x.codec) {
						continue
					}
					n++
					total += int(x.logical)
					if training[x.sha] {
						overlap = true
					}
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
				t.Logf("MA1466 shape family=%s seal=%d pack=%d records=%d manifests=%d logical=%d meta=%d eligible=%t", name, sealEvery, pi, n, mans, total, manBytes, eligible)
				if overlap || !eligible || n < smallContextMinRecords {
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
					size, blocks, ns, net int64
					presets, held         int
					id                    [32]byte
					route                 string
				}
				for arm := range vals {
					start := time.Now()
					var path string
					var es []packEntry
					var e error
					var predicted int64
					if arm == 0 {
						path, es, e = s.stagePack(tierHot, cs, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
					} else {
						path, es, vals[arm].route, predicted, vals[arm].net, vals[arm].held, e = ma1466LiteralRescue(s, cs, read, ctx)
					}
					vals[arm].ns = time.Since(start).Nanoseconds()
					mustOK(t, e)
					proof, rows, e := verifyPackFile(path)
					mustOK(t, e)
					if len(rows) != len(es) {
						t.Fatal("incomplete pack verification")
					}
					body, e := os.ReadFile(path)
					mustOK(t, e)
					vals[arm].id = sha256.Sum256(body)
					if arm == 1 && predicted != proof.size {
						t.Fatal("exact size calculation did not match the packed file", predicted, proof.size)
					}
					ordinary := 0
					for _, row := range rows {
						if row.codec == packCodecPreset {
							vals[arm].presets++
						}
						if !isPackDict(row.codec) {
							if len(inputs[row.sha]) != int(row.logical) {
								t.Fatal("different canonical record")
							}
							ordinary++
						}
					}
					if ordinary != n {
						t.Fatal("missing native row")
					}
					fs, e := os.Stat(path)
					mustOK(t, e)
					st, ok := fs.Sys().(*syscall.Stat_t)
					if !ok {
						t.Fatal("missing file allocation")
					}
					vals[arm].size, vals[arm].blocks = proof.size, st.Blocks*512
					mustOK(t, os.Remove(path))
				}
				a, b := vals[0], vals[1]
				if b.route != "literal" && a.id != b.id {
					t.Fatal("guarded unchanged route changed the stock pack")
				}
				if b.route == "literal" && (a.presets != 0 || a.size-b.size != b.net || b.net < 4096) {
					t.Fatal("literal route failed exact non-regression")
				}
				t.Logf("MA1466 priced family=%s shift=%s pack=%d n=%d route=%s stock=%d alt=%d stock_blocks=%d alt_blocks=%d net=%d held=%d stock_ns=%d alt_ns=%d",
					name, shape, pi, n, b.route, a.size, b.size, a.blocks, b.blocks, b.net, b.held, a.ns, b.ns)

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
