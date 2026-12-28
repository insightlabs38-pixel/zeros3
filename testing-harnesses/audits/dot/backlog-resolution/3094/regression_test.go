package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
)

type tfReader3087 struct {
	r *bytes.Reader
	n int
}

func (r *tfReader3087) Read(p []byte) (int, error) { return r.r.Read(p[:min(len(p), r.n)]) }
func tfRefs3087(t *testing.T, b []byte, n int, stock bool) []chunkRef {
	t.Helper()
	c := newCDCChunker(&tfReader3087{bytes.NewReader(b), n})
	defer c.release()
	if stock {
		c.pq.state = pqDone
	}
	var refs []chunkRef
	pos := 0
	for {
		v, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		if len(v) == 0 || !bytes.Equal(v, b[pos:pos+len(v)]) {
			t.Fatal("scanner exact source")
		}
		h := sha256.Sum256(v)
		refs = append(refs, chunkRef{SHA256: hex.EncodeToString(h[:]), Length: int64(len(v))})
		pos += len(v)
	}
	if pos != len(b) {
		t.Fatal("scanner coverage")
	}
	return refs
}
func TestBacklogNativeTIFFPrefixCuts3087(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var sources []struct {
		Root, File, SHA     string
		Compatible64kPrefix bool `json:"compatible_64k_prefix"`
		Wire                int
	}
	p, e := os.ReadFile("/tmp/zs-resume/studies/3086/out/result.json")
	must(e)
	must(json.Unmarshal(p, &sources))
	base := "/workspace/scratch/59970b1bf780/"
	var bodies [][]byte
	var refs [2][][]chunkRef
	for _, x := range sources {
		if x.File != "tiled-deflate.tif" && x.File != "cog-deflate.tif" && x.File != "sparse-deflate.tif" {
			continue
		}
		b, e := os.ReadFile(filepath.Join(base, x.Root, x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual TIFF source")
		}
		bodies = append(bodies, b)
		a, c := tfRefs3087(t, b, 65536, true), tfRefs3087(t, b, 65536, false)
		for _, n := range []int{17, 4096} {
			if !reflect.DeepEqual(c, tfRefs3087(t, b, n, false)) {
				t.Fatal("TIFF delivery geometry", n)
			}
		}
		refs[0] = append(refs[0], a)
		refs[1] = append(refs[1], c)
	}
	if len(bodies) != 3 {
		t.Fatal("actual matched sources")
	}
	account := func(s *Store, arm int) (pack, whole, logical int64) {
		s.sealSegments()
		rr, e := s.reachabilityScan(false, nil)
		must(e)
		if !rr.OK() {
			t.Fatal(rr.Issues)
		}
		_, e = s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
		must(e)
		must(filepath.WalkDir(s.root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type().IsRegular() {
				v, e := d.Info()
				if e != nil {
					return e
				}
				n := v.Sys().(*syscall.Stat_t).Blocks * 512
				whole += n
				if filepath.Ext(p) == ".pack" {
					pack += n
				}
			}
			return nil
		}))
		unique := map[[32]byte]int64{}
		for i, b := range bodies {
			key := fmt.Sprint(i)
			_, m, e := s.headServed("family", key)
			must(e)
			if m.chunkCount() != len(refs[arm][i]) {
				t.Fatal("native chunk count", arm, i, m.chunkCount(), len(refs[arm][i]))
			}
			for j, r := range refs[arm][i] {
				sum := m.sum(j)
				if m.length(j) != r.Length || hex.EncodeToString(sum[:]) != r.SHA256 {
					t.Fatal("native canonical chunk", arm, i, j)
				}
				unique[sum] = r.Length
			}
			_, got, e := s.GetObject("family", key)
			must(e)
			if !bytes.Equal(got, b) {
				t.Fatal("exact ordinary object")
			}
		}
		for _, n := range unique {
			logical += n
		}
		v, e := s.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		t.Logf("actual TIFF matched layouts arm=%d pack=%d whole=%d unique=%d chunks=%d", arm, pack, whole, logical, len(unique))
		return
	}
	var pack, whole, logical [2]int64
	for arm := 0; arm < 2; arm++ {
		s, e := OpenStore(t.TempDir())
		must(e)
		must(s.CreateBucket("family"))
		for i, b := range bodies {
			key := fmt.Sprint(i)
			if arm == 1 {
				_, e = s.PutObject("family", key, b, "application/octet-stream", nil)
				must(e)
				continue
			}
			func() {
				must(s.HeadBucket("family"))
				defer s.beginOp()()
				n := int64(len(b))
				hold, e := s.admitBudget(t.Context(), "family", key, n, "", 0, false)
				must(e)
				defer hold.release()
				release, e := s.ingestSlots.acquireFor(t.Context(), s.slotOwner("family", key))
				must(e)
				defer release()
				adm, e := s.space.admit(s.root, 0)
				must(e)
				defer adm.release()
				expect := &xdBaseRef{SHA: sha256.Sum256(b), Size: n}
				ing, e := s.ingestStream(hold.wrap(bytes.NewReader(b), n), true, ingestOptions{size: n, expected: expect, cuts: func(int64) int64 { return math.MaxInt64 }, overlapFlush: true})
				must(e)
				ing.budget = hold
				if ing.size != n || ing.objSHA256 != expect.SHA {
					ing.finishIngest()
					t.Fatal("complete source")
				}
				_, e = s.commitIngested("family", key, ing, "application/octet-stream", nil, putCondition{})
				must(e)
			}()
		}
		pack[arm], whole[arm], logical[arm] = account(s, arm)
		must(s.Close())
	}
	if pack[1] >= pack[0] || logical[1] >= logical[0] {
		t.Fatal("no actual native ordinary gain", pack, logical)
	}
	// Actual independent producer prefix geometry, including big endian planar
	// tiled, COG Zstd/LZW, and explicit ordinary strip fallback.
	for _, x := range sources {
		b, e := os.ReadFile(filepath.Join(base, x.Root, x.File))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual layout source identity")
		}
		_, _, recognized := tiffPrefixPhysicalCuts(b)
		want := x.Compatible64kPrefix && x.File != "big-endian-planar.tif"
		if recognized != want {
			t.Fatal("actual prefix recognition", x.File, recognized, x.Compatible64kPrefix)
		}
		a, c := tfRefs3087(t, b, 65536, true), tfRefs3087(t, b, 65536, false)
		if !reflect.DeepEqual(c, tfRefs3087(t, b, 4096, false)) || len(c) > 2*len(a)+8 {
			t.Fatal("format delivery or cut debt", x.File, len(a), len(c))
		}
		if !recognized && !reflect.DeepEqual(a, c) {
			t.Fatal("strip/planar fallback changed chunks")
		}
		t.Logf("actual layout %s bytes=%d stock/native=%d/%d", x.File, len(b), len(a), len(c))
	}
	p, e = os.ReadFile("/tmp/zs-resume/studies/3055/out/result.json")
	must(e)
	var meta []struct{ File string }
	must(json.Unmarshal(p, &meta))
	b, e := os.ReadFile(filepath.Join(base, "zs-tiledb-metahistory3055/__meta", meta[0].File))
	must(e)
	if !reflect.DeepEqual(tfRefs3087(t, b, 65536, true), tfRefs3087(t, b, 17, false)) {
		t.Fatal("independent TileDB format fallback")
	}
	var large struct {
		File    string
		Wire    int
		WireSHA string `json:"wire_sha"`
	}
	p, e = os.ReadFile("/tmp/zs-resume/studies/3084/out/result.json")
	must(e)
	must(json.Unmarshal(p, &large))
	b, e = os.ReadFile(filepath.Join(base, "zs-cog-multipart3084", large.File))
	must(e)
	if len(b) != large.Wire || len(b) <= 10<<20 || fmt.Sprintf("%x", sha256.Sum256(b)) != large.WireSHA {
		t.Fatal("actual large COG source")
	}
	a, c := tfRefs3087(t, b, 65536, true), tfRefs3087(t, b, 65536, false)
	if !reflect.DeepEqual(c, tfRefs3087(t, b, 4096, false)) || len(c) > 2*len(a)+8 {
		t.Fatal("large delivery or cut debt", len(a), len(c))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer func() { must(s.Close()) }()
	must(s.CreateBucket("family"))
	_, e = s.PutObject("family", "direct", b, "application/octet-stream", nil)
	must(e)
	id, e := s.CreateMultipartUpload("family", "multipart", "", nil)
	must(e)
	var parts []completedPart
	for i, v := range [][]byte{b[:5<<20], b[5<<20 : 10<<20], b[10<<20:]} {
		ing, e := s.ingestStream(bytes.NewReader(v), true, ingestOptions{size: int64(len(v)), part: i + 1})
		must(e)
		tag, e := s.commitPart("family", "multipart", id, i+1, ing)
		must(e)
		parts = append(parts, completedPart{PartNumber: i + 1, ETag: tag})
	}
	must(s.Close())
	s, e = OpenStore(s.root)
	must(e)
	_, _, e = s.CompleteMultipartUpload("family", "multipart", id, parts)
	must(e)
	for _, key := range []string{"direct", "multipart"} {
		_, m, e := s.headServed("family", key)
		must(e)
		if m.chunkCount() != len(c) {
			t.Fatal("actual direct/multipart canonical count", key, m.chunkCount(), len(c))
		}
		for j, r := range c {
			sum := m.sum(j)
			if m.length(j) != r.Length || hex.EncodeToString(sum[:]) != r.SHA256 {
				t.Fatal("actual canonical multipart chunk", key, j)
			}
		}
		_, got, e := s.GetObject("family", key)
		must(e)
		if !bytes.Equal(got, b) {
			t.Fatal("multipart original bytes", key)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual large COG stock/native chunks=%d/%d, multipart reopened exact", len(a), len(c))
}
