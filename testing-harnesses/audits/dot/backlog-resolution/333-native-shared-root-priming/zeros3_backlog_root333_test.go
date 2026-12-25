package main

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func root333Files(t *testing.T, dir, ext string, n int) [][]byte {
	t.Helper()
	var paths []string
	e := filepath.WalkDir(dir, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() && filepath.Ext(p) == ext {
			paths = append(paths, p)
		}
		return nil
	})
	if e != nil || len(paths) == 0 {
		t.Fatal(dir, e)
	}
	slices.Sort(paths)
	n = min(n, len(paths))
	var out [][]byte
	for i := range n {
		b, e := os.ReadFile(paths[i*len(paths)/n])
		if e != nil {
			t.Fatal(e)
		}
		if len(b) > 0 && len(b) <= 256<<10 {
			out = append(out, b)
		}
	}
	return out
}

func root333Panel(t *testing.T, name string, roots [][]byte) {
	t.Helper()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	data := map[[32]byte][]byte{}
	freq := map[[32]byte]int{}
	var batch []compactCandidate
	var logical, usedRoots int
	for i, b := range roots {
		if len(b) == 0 {
			continue
		}
		if logical+len(b) > 12<<20 {
			break
		}
		logical += len(b)
		usedRoots++
		k := fmt.Sprintf("v/%06d", i)
		if _, e = seal199Put(s, "b", k, b, "application/octet-stream", nil); e != nil {
			t.Fatal(e)
		}
		_, ent, e := s.ListVersions("b", k)
		if e != nil || ent == nil {
			t.Fatal("root", e)
		}
		m, _, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		off := int64(0)
		seen := map[[32]byte]bool{}
		for _, c := range m.Chunks {
			sum, e := decodeHexSHA256(c.SHA256)
			if e != nil || c.Length < 0 || off+c.Length > int64(len(b)) {
				t.Fatal("manifest", e)
			}
			p := b[off : off+c.Length]
			off += c.Length
			if sha256.Sum256(p) != sum {
				t.Fatal("native chunk geometry")
			}
			if !seen[sum] {
				freq[sum]++
				seen[sum] = true
			}
			if data[sum] == nil {
				data[sum] = bytes.Clone(p)
				batch = append(batch, compactCandidate{sum: sum, size: int64(len(p))})
			}
		}
		if off != int64(len(b)) {
			t.Fatal("native root closure", off, len(b))
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("native root verification", e, v.Issues)
	}
	var shared []compactCandidate
	var unique, sharedBytes int64
	for _, c := range batch {
		unique += c.size
		if freq[c.sum] >= 2 {
			shared = append(shared, c)
			sharedBytes += c.size
		}
	}
	slices.SortFunc(shared, func(a, b compactCandidate) int {
		return cmp.Or(cmp.Compare(freq[b.sum], freq[a.sum]), bytes.Compare(a.sum[:], b.sum[:]))
	})
	read := func(k [32]byte) ([]byte, error) {
		p, ok := data[k]
		if !ok {
			return nil, fmt.Errorf("unknown native chunk")
		}
		return p, nil
	}
	t.Logf("family=%s source_logical=%d roots_used=%d unique_chunks=%d unique_payload=%d shared_chunks=%d shared_unique_payload=%d", name, logical, usedRoots, len(batch), unique, len(shared), sharedBytes)
	for _, arm := range []struct {
		name   string
		budget int
	}{{"native-selected", -1}, {"no-dict", 0}, {"shared-32k", 32 << 10}, {"shared-128k", 128 << 10}} {
		var wanted []byte
		if arm.budget > 0 {
			for _, c := range shared {
				// Shared content already exists in this native cohort. Preserve all
				// ordinary records and charge the actual dual dictionary completely.
				// A larger shared chunk contributes a deterministic prefix only.
				room := arm.budget - len(wanted)
				if room <= 0 {
					break
				}
				wanted = append(wanted, data[c.sum][:min(room, len(data[c.sum]))]...)
			}
			if len(wanted) < 1024 {
				t.Logf("family=%s arm=%s insufficient shared prefix=%d", name, arm.name, len(wanted))
				continue
			}
		}
		backlogRoot333Override = nil
		if arm.budget >= 0 {
			backlogRoot333Override = func(b []compactCandidate, read func([32]byte) ([]byte, error)) *packDict {
				if arm.budget == 0 {
					return nil
				}
				return newNativeDict(wanted, b)
			}
		}
		at := time.Now()
		p, _, e := s.stagePack(tierCold, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
		dur := time.Since(at)
		if e != nil || p == "" {
			t.Fatal("owned native pack", arm.name, e)
		}
		seen := map[[32]byte]bool{}
		var dictBytes, dictLogical, primed int64
		info, entries, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
			if body, ok := data[r.sha]; ok {
				if !bytes.Equal(body, logical) {
					return false
				}
				seen[r.sha] = true
			}
			if r.codec == packCodecNativeDict {
				dictBytes += int64(r.stored) + r.recHdr() + packIndexEntrySize
				dictLogical += int64(r.logical)
			}
			return true
		})
		if e != nil || len(seen) != len(batch) {
			t.Fatal("native pack exact", e, len(seen), len(batch))
		}
		for _, r := range entries {
			if !isPackDict(r.codec) {
				primed += int64(r.stored)
			}
		}
		t.Logf("family=%s arm=%s requested_context=%d actual_dict_record_bytes=%d actual_dict_logical=%d pack_bytes=%d encoded_data_payload=%d records=%d encode_wall=%s", name, arm.name, len(wanted), dictBytes, dictLogical, info.size, primed, len(entries), dur)
		if e = os.Remove(p); e != nil {
			t.Fatal(e)
		}
	}
}
func TestBacklogRoot333(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	old := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = old; backlogRoot333Override = nil }()
	for _, f := range []struct {
		name, path, ext string
		versions        []string
	}{{"locale-js", "ref64-structured/formatjs-locale", ".js", []string{"01", "02"}}, {"cldr-json", "ref64-structured/cldr-dates", ".json", []string{"01", "02"}}, {"gateway-crd", "ref72-structured/gateway-crd", ".yaml", []string{"01", "03", "05"}}} {
		t.Run(f.name, func(t *testing.T) {
			var all [][]byte
			for _, id := range f.versions {
				all = append(all, root333Files(t, filepath.Join(root, f.path, id), f.ext, 96)...)
			}
			root333Panel(t, f.name, all)
		})
	}
}
