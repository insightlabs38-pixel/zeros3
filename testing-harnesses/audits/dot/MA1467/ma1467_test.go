package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA1467DefaultSealAndExistingPresetGuard(t *testing.T) {
	if segTargetBytes != 32<<20 || segMinSealBytes != 8<<20 {
		t.Fatal("fixture relies on production seal thresholds")
	}
	for ci, name := range []string{"libpng", "pingora", "long-default"} {
		root := t.TempDir()
		s, e := OpenStore(root)
		mustOK(t, e)
		mustOK(t, s.CreateBucket("source"))
		known := map[[32]byte]bool{}
		var source []ma1467Item
		if name == "long-default" {
			for i := 0; i < 170; i++ {
				source = append(source, ma1467Item{df72Text(14900+i, 256<<10), fmt.Sprint(i)})
			}
		} else {
			in := ma1467Load(t, name)
			for i := 0; i < 192; i++ {
				source = append(source, in[i*len(in)/192])
			}
		}
		bytesIn := int64(0)
		for i, v := range source {
			key := fmt.Sprintf("obj-%04d", i)
			_, e := s.PutObject("source", key, v.b, "application/octet-stream", map[string]string{"family": name, "mode": "realistic-release-import"})
			mustOK(t, e)
			data := df71ManifestBytes(t, s, "source", key)
			known[sha256.Sum256(data)] = true
			bytesIn += int64(len(v.b))
		}
		mustOK(t, s.Close())
		s, e = OpenStore(root)
		mustOK(t, e)
		for _, forced := range []bool{false, true} {
			if forced {
				s.sealSegments()
			}
			st := s.packSnap()
			eligible, maxN, sealed, active := 0, 0, 0, 0
			for _, p := range st.packs {
				if !isPackFileName(filepath.Base(p.path)) {
					active++
					continue
				}
				sealed++
				_, rows, e := loadPackFile(p.path)
				mustOK(t, e)
				manifests, total := 0, 0
				for _, r := range rows {
					if isPackDict(r.codec) {
						continue
					}
					total++
					if known[r.sha] {
						manifests++
					}
				}
				if total >= smallContextMinRecords && total <= 128 && manifests*2 >= total {
					eligible++
				}
				maxN = max(maxN, total)
			}
			t.Logf("MA1467 seal family=%s forced=%t writes=%d body_bytes=%d packs=%d active_segments=%d eligible=%d max_records=%d", name, forced, len(source), bytesIn, sealed, active, eligible, maxN)
		}
		j := len(source) / 2
		_, b, e := s.GetObject("source", fmt.Sprintf("obj-%04d", j))
		mustOK(t, e)
		if !bytes.Equal(b, source[j].b) {
			t.Fatalf("real reopen mismatch %d", ci)
		}
		mustOK(t, s.Close())
	}
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	for _, name := range []string{"repeated", "shifted"} {
		var cs []compactCandidate
		objects := map[[32]byte][]byte{}
		for i := 0; i < 512; i++ {
			x, e := encodeCompactManifest(lr501Manifest(i+6000, name))
			mustOK(t, e)
			h := sha256.Sum256(x)
			objects[h] = x
			cs = append(cs, compactCandidate{sum: h, size: int64(len(x))})
		}
		read := func(h [32]byte) ([]byte, error) {
			q := objects[h]
			if q == nil {
				return nil, errors.New("unknown test row")
			}
			return q, nil
		}
		p, _, e := s.stagePack(tierHot, cs, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
		mustOK(t, e)
		q, _, route, pred, _, held, e := ma1466LiteralRescue(s, cs, read, []byte("unrelated held-out preset vocabulary"))
		mustOK(t, e)
		a, e := os.ReadFile(p)
		mustOK(t, e)
		b, e := os.ReadFile(q)
		mustOK(t, e)
		if route != "stock" || pred != int64(len(a)) || held != 0 || !bytes.Equal(a, b) {
			t.Fatal("the approved stock context was replaced", name, route)
		}
		if m, _, e := verifyPackFile(q); e != nil || m.size != int64(len(a)) {
			t.Fatal("stock guard failed full verification", e)
		}
		mustOK(t, os.Remove(p))
		mustOK(t, os.Remove(q))
		t.Logf("MA1467 stock_guard cohort=%s exact=%d", name, len(a))
	}
}
