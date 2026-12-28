package main

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestBacklogNativeCRAMBlockView2902(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type source struct {
		Source                    string
		Bytes, Containers, Blocks int
		SHA256                    string
		Terminal                  bool
		Version                   []int
	}
	var ext []source
	b, e := os.ReadFile("/tmp/zs-resume/studies/2894/out/result.json")
	must(e)
	must(json.Unmarshal(b, &ext))
	if len(ext) != 5 {
		t.Fatal("actual CRAM fixtures")
	}
	dir := "/workspace/scratch/59970b1bf780/zs-cram2894"
	type oracle struct {
		n   int64
		sha string
	}
	expected := map[string]oracle{}
	in, e := os.Open("/tmp/zs-resume/studies/2902/reference/standard.tsv")
	must(e)
	sc := bufio.NewScanner(in)
	for sc.Scan() {
		f := strings.Split(sc.Text(), "\t")
		if len(f) != 5 {
			t.Fatal(f)
		}
		n, e := strconv.ParseInt(f[3], 10, 64)
		must(e)
		expected[f[0]+"/"+f[2]] = oracle{n, f[4]}
	}
	must(sc.Err())
	must(in.Close())
	var rans struct {
		Rows []struct {
			Source                  string
			Method, Offset, Decoded int
			PlainSHA                string `json:"plain_sha"`
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/2897/out/result.json")
	must(e)
	must(json.Unmarshal(b, &rans))
	for _, x := range rans.Rows {
		if x.Method == 4 {
			expected[fmt.Sprintf("%s/%d", x.Source, x.Offset)] = oracle{int64(x.Decoded), x.PlainSHA}
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.FileTreeCreate()
	must(e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put := func(w *FileTree, name string, data []byte) {
		f, e := w.OpenFile("/"+name, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		must(e)
		n, e := f.WriteAt(data, 0)
		must(e)
		if n != len(data) {
			t.Fatal(n)
		}
		must(f.Close())
	}
	data := map[string][]byte{}
	for _, x := range ext {
		r, e := os.ReadFile(filepath.Join(dir, x.Source))
		must(e)
		if fmt.Sprintf("%x", sha256.Sum256(r)) != x.SHA256 {
			t.Fatal("actual producer pin")
		}
		data[x.Source] = r
		put(w, x.Source, r)
	}
	truncated := data["quickcheck30-truncated.cram"]
	complete := data["quickcheck30.cram"]
	if len(truncated) >= len(complete) || !bytes.Equal(truncated, complete[:len(truncated)]) {
		t.Fatal("actual producer prefix identity")
	}
	bad := bytes.Clone(data["quickcheck30.cram"])
	bad[len(bad)-1] ^= 1
	put(w, "bad.cram", bad)
	mid := bytes.Clone(data["quickcheck30-truncated.cram"])
	put(w, "mid.cram", mid[:len(mid)-1])
	root, e = w.Commit()
	must(e)
	must(w.Close())
	var pinned *CRAMBlockView
	for _, x := range ext {
		if !x.Terminal {
			if v, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, root.Gen, "/"+x.Source, false, 0); e == nil {
				v.Close()
				t.Fatal("missing required terminal accepted as complete")
			}
		}
		v, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, root.Gen, "/"+x.Source, !x.Terminal, 0)
		must(e)
		info := v.Info()
		if info.Tree != root.Tree || info.Generation != root.Gen || info.RootSHA256 != root.commit || info.Size != int64(x.Bytes) || fmt.Sprintf("%x", info.SHA256) != x.SHA256 || info.ContainerCount != x.Containers || info.BlockCount != x.Blocks || info.TerminalEOF != x.Terminal || int(info.Minor) != x.Version[1] {
			t.Fatal("actual source indexed geometry", x.Source, info)
		}
		for i := 0; i < info.ContainerCount; i++ {
			c, e := v.Container(i)
			must(e)
			if c.FirstBlock < 0 || c.FirstBlock+c.BlockCount > info.BlockCount {
				t.Fatal("container index")
			}
			if len(c.Landmarks) > 0 {
				saved := c.Landmarks[0]
				c.Landmarks[0] = -1
				c2, e := v.Container(i)
				must(e)
				if c2.Landmarks[0] != saved {
					t.Fatal("immutable landmark metadata")
				}
			}
		}
		decoded, opaque := 0, 0
		for i := 0; i < info.BlockCount; i++ {
			q, e := v.Block(i)
			must(e)
			want := data[x.Source][q.Offset : q.Offset+q.CompressedSize]
			if sha256.Sum256(want) != q.SHA256 {
				t.Fatal("exact block source")
			}
			p := make([]byte, len(want))
			n, e := v.ReadRawAt(i, p, 0)
			must(e)
			if n != len(p) || !bytes.Equal(p, want) {
				t.Fatal("exact opaque raw block")
			}
			if len(want) > 1 {
				off := int64(len(want) / 2)
				p = make([]byte, 7)
				n, e = v.ReadRawAt(i, p, off)
				nn := min(len(want)-int(off), len(p))
				if n != nn || !bytes.Equal(p[:n], want[off:off+int64(n)]) || nn < len(p) && !errors.Is(e, io.EOF) || nn == len(p) && e != nil {
					t.Fatal("selected block", x.Source, i, n, e)
				}
			}
			key := fmt.Sprintf("%s/%d", x.Source, q.Offset)
			o, known := expected[key]
			if !known && x.Source == "quickcheck30-truncated.cram" {
				// Actual producer fixture is exact complete-source prefix, so
				// independently verified compressed offsets and rANS oracle remain identical.
				o, known = expected[fmt.Sprintf("quickcheck30.cram/%d", q.Offset)]
			}
			if known && q.Method != 3 {
				p, e = v.DecodeBlock(i, max(q.DecodedSize, q.CompressedSize))
				must(e)
				if int64(len(p)) != o.n || fmt.Sprintf("%x", sha256.Sum256(p)) != o.sha {
					t.Fatal("independent decoded primitive", x.Source, i, q.Method)
				}
				decoded++
			} else if !known {
				if _, e = v.DecodeBlock(i, max(q.DecodedSize, q.CompressedSize)); !errors.Is(e, errRepUnsupported) {
					t.Fatal("opaque codec should not be claimed supported", x.Source, i, q.Method, e)
				}
				opaque++
			}
			if max(q.DecodedSize, q.CompressedSize) > 0 {
				if _, e = v.DecodeBlock(i, max(q.DecodedSize, q.CompressedSize)-1); e == nil {
					t.Fatal("explicit decode allocation budget")
				}
			}
		}
		t.Logf("actual native immutable CRAM=%s containers=%d blocks=%d decoded independently verified=%d opaque=%d terminal=%v", x.Source, info.ContainerCount, info.BlockCount, decoded, opaque, info.TerminalEOF)
		if x.Source == "quickcheck30.cram" {
			pinned = v
		} else {
			must(v.Close())
		}
	}
	if pinned == nil {
		t.Fatal("old root not pinned")
	}
	for _, name := range []string{"bad.cram", "mid.cram"} {
		if v, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, root.Gen, "/"+name, true, 0); e == nil {
			v.Close()
			t.Fatal("invalid framing", name)
		}
	}
	if v, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, root.Gen, "/quickcheck30.cram", false, 128); e == nil {
		v.Close()
		t.Fatal("index charge")
	}
	c, cancel := context.WithCancel(context.Background())
	cancel()
	if v, e := s.FileTreeOpenCRAM(c, root.Tree, root.Gen, "/quickcheck30.cram", false, 0); !errors.Is(e, context.Canceled) {
		if v != nil {
			v.Close()
		}
		t.Fatal("canceled", e)
	}
	old := root.Gen
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	must(e)
	put(w, "quickcheck30.cram", data["range.cram"])
	root, e = w.Commit()
	must(e)
	must(w.Close())
	if e = s.FileTreeDeleteGeneration(root.Tree, old); e == nil {
		t.Fatal("old reader pin lost")
	}
	if pinned.Info().Generation != old || pinned.Info().SHA256 != sha256.Sum256(data["quickcheck30.cram"]) {
		t.Fatal("old source identity")
	}
	fresh, e := s.FileTreeOpenCRAM(context.Background(), root.Tree, 0, "/quickcheck30.cram", false, 0)
	must(e)
	if fresh.Info().SHA256 != sha256.Sum256(data["range.cram"]) {
		t.Fatal("new source")
	}
	must(pinned.Close())
	must(s.FileTreeDeleteGeneration(root.Tree, old))
	if _, e = pinned.Block(0); !errors.Is(e, fs.ErrClosed) {
		t.Fatal("closed view")
	}
	must(fresh.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
func TestBacklogNativeCRAMRANSGraph2904(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() {
		if s != nil {
			s.Close()
		}
	}()
	must(s.CreateBucket("cram"))
	rawDir := "/workspace/scratch/59970b1bf780/zs-cram2894"
	load := func(name string) ([]byte, manifestV1) {
		raw, e := os.ReadFile(filepath.Join(rawDir, name))
		must(e)
		node, e := s.PutObject("cram", name, raw, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(node.manifestUUID, node.manifestSHA256)
		must(e)
		return raw, m
	}
	_, opaque := load("mpileup1.cram")
	if _, _, e = s.repConstructAt(opaque, nil, nil, 0, true); !errors.Is(e, errRepUnsupported) {
		t.Fatal("rANS4x16-only source should remain raw", e)
	}
	_, trunc := load("quickcheck30-truncated.cram")
	if _, _, e = s.repConstructAt(trunc, nil, nil, 0, true); !errors.Is(e, errRepUnsupported) {
		t.Fatal("incomplete source should remain raw", e)
	}
	if slices.Contains(s.formatSnapshot().Features, cramRANSFeature) {
		t.Fatal("unsupported source raised feature")
	}
	type item struct {
		raw []byte
		m   manifestV1
		sha [32]byte
	}
	var items []item
	for _, name := range []string{"largeaux-java.cram", "quickcheck30.cram", "range.cram"} {
		raw, m := load(name)
		at := time.Now()
		if len(items) == 0 {
			// Dry planning proof has no format write, and no root publication.
			mem := map[[32]byte][]byte{}
			r, _, e := s.repConstructMem(m, nil, nil, 0, false, mem)
			must(e)
			if r == nil || slices.Contains(s.formatSnapshot().Features, cramRANSFeature) {
				t.Fatal("planning changed capability")
			}
			if _, e = s.loadRepRoot(m.ManifestUUID); e == nil {
				t.Fatal("planning published root")
			}
		}
		if e = s.repBuild(m); e != nil {
			if name == "range.cram" && errors.Is(e, errRepUnsupported) {
				t.Log("no qualifying actual range CRAM block")
				continue
			}
			t.Fatal(name, e)
		}
		if !slices.Contains(s.formatSnapshot().Features, cramRANSFeature) {
			t.Fatal("durable capability absent before root")
		}
		r, e := s.loadRepRoot(m.ManifestUUID)
		must(e)
		need, e := s.repRootReplay(r)
		must(e)
		if !need.cramRANS {
			t.Fatal("actual closure capability not found")
		}
		src := s.newRepSource(r.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		rep, e := env.loadRep(r.Rep)
		must(e)
		if rep.Kind != repKindConcat {
			t.Fatal("ordinary outer graph")
		}
		children := 0
		var structured, pos int64
		var starts []int64
		for _, x := range rep.Members {
			if x.Role == repDerived {
				ch, e := env.loadRep(x.Child)
				must(e)
				if ch.Kind != repKindCRAMRANS {
					t.Fatal("unexpected child")
				}
				children++
				structured += x.Size
				starts = append(starts, pos)
			}
			pos += x.Size
		}
		if children == 0 || pos != int64(len(raw)) {
			t.Fatal("no actual derived primitive")
		}
		n, h, e := env.reconstruct(r.Rep, io.Discard)
		must(e)
		src.close()
		if n != int64(len(raw)) || h != sha256.Sum256(raw) {
			t.Fatal("exact outer CRAM")
		}
		for _, off := range append(starts, 0, int64(len(raw)-1)) {
			lo := max(0, off-3)
			end := min(int64(len(raw))-1, lo+4095)
			rr, e := s.repOpenReader(m, byteRange{lo, end})
			must(e)
			if rr == nil {
				t.Fatal("native selected range fallback", name, lo)
			}
			var out bytes.Buffer
			for {
				p, e := rr.next()
				out.Write(p)
				if e == io.EOF {
					break
				}
				must(e)
			}
			rr.close()
			if !bytes.Equal(out.Bytes(), raw[lo:end+1]) {
				t.Fatal("selected wire", name, lo)
			}
		}
		cl, e := s.repClosureOf(r)
		must(e)
		var closure int64
		for _, c := range cl.chunks {
			closure += c.Length
		}
		sha := sha256.Sum256(raw)
		rec := &authRecord{SHA: sha, Size: int64(len(raw)), Gen: 1, Form: authFormRep, Root: r}
		feats, e := s.authRecordFeatures(rec)
		must(e)
		if !slices.Contains(feats, cramRANSFeature) {
			t.Fatal("authority feature missing")
		}
		_, _, e = s.authProve(rec, 4)
		must(e)
		must(s.authPublish(rec))
		old := s.AuthorityCaps()
		old.Features = slices.DeleteFunc(old.Features, func(f string) bool { return f == cramRANSFeature })
		var frame bytes.Buffer
		if e = s.ExportAuthorityClosureFor(sha, old, nil, &frame); !errors.Is(e, errAuthTransferUnsupported) || frame.Len() != 0 {
			t.Fatal("old-peer native transfer not rejected", e, frame.Len())
		}
		must(s.ExportAuthorityClosureFor(sha, s.AuthorityCaps(), nil, &frame))
		dst, e := OpenStore(t.TempDir())
		must(e)
		must(dst.ImportAuthorityClosure(bytes.NewReader(frame.Bytes())))
		if !slices.Contains(dst.formatSnapshot().Features, cramRANSFeature) {
			t.Fatal("import feature not persisted")
		}
		ac := dst.newAuthCtx()
		body, _, e := ac.body(sha, int64(len(raw)), 1)
		must(e)
		p := make([]byte, len(raw))
		n2, e := body.ReadAt(p, 0)
		if n2 != len(p) || e != nil && e != io.EOF || !bytes.Equal(raw, p) {
			t.Fatal("native imported exact authority")
		}
		ac.close()
		must(dst.Close())
		items = append(items, item{raw, m, sha})
		t.Logf("actual native CRAM=%s children=%d structured=%d/%d unique logical closure=%d authority transfer bytes=%d build/proof=%s", name, children, structured, len(raw), closure, frame.Len(), time.Since(at))
	}
	if len(items) < 2 {
		t.Fatal("needed two genuine native roots")
	}
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	_, e = s.repack(&rr, repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	s = nil
	s, e = OpenStore(dir)
	must(e)
	if !slices.Contains(s.formatSnapshot().Features, cramRANSFeature) {
		t.Fatal("reopen feature")
	}
	ac := s.newAuthCtx()
	defer ac.close()
	for _, x := range items {
		body, _, e := ac.body(x.sha, int64(len(x.raw)), 1)
		must(e)
		p := make([]byte, len(x.raw))
		n, e := body.ReadAt(p, 0)
		if n != len(p) || e != nil && e != io.EOF || !bytes.Equal(p, x.raw) {
			t.Fatal("actual reopen authority exact")
		}
	}
}
func TestBacklogNativeCRAMRANSReadModel2908(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/workspace/scratch/59970b1bf780/zs-cram2905"
	type row struct {
		Name, SHA256 string
		Bytes        int
	}
	var rows []row
	b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	must(e)
	must(json.Unmarshal(b, &rows))
	newStore := func() *Store { s, e := OpenStore(t.TempDir()); must(e); must(s.CreateBucket("cram")); return s }
	plan, keep := newStore(), newStore()
	defer plan.Close()
	defer keep.Close()
	put := func(s *Store, key string, raw []byte) manifestV1 {
		ent, e := s.PutObject("cram", key, raw, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		must(e)
		return m
	}
	for _, x := range rows {
		raw, e := os.ReadFile(filepath.Join(dir, x.Name))
		must(e)
		if len(raw) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA256 {
			t.Fatal("actual family identity")
		}
		put(plan, x.Name, raw)
		if x.Name == "largeaux-java-original.cram" || x.Name == "quickcheck30-original.cram" {
			m := put(keep, x.Name, raw)
			must(keep.repBuild(m))
			r, e := keep.loadRepRoot(m.ManifestUUID)
			must(e)
			rec := &authRecord{SHA: sha256.Sum256(raw), Size: int64(len(raw)), Gen: 1, Form: authFormRep, Root: r}
			_, _, e = keep.authProve(rec, 4)
			must(e)
			must(keep.authPublish(rec))
		}
	}
	policy := func(profile string) OptimizePolicy {
		return (OptimizePolicy{AuthPolicy: AuthPolicy{Apply: false, AllowDelta: false, AllowRep: true, CodecReplay: true, MinObject: 1024, MinRepGroup: 2, Workers: 1, MaxDepth: 2, MaxBases: 1, Candidates: 4, Order: "newest", NoZN7: true}, Profile: profile, Algorithm: "global"}).norm()
	}
	verify := func(g *rgGraph, m *rgCRAMReadModel, size int64) {
		if m == nil || len(m.head) == 0 || len(m.segs) == 0 {
			t.Fatal("exact native model absent")
		}
		var at int64
		count := 0
		for _, sg := range m.segs {
			if sg.out != at || sg.end <= sg.out || len(sg.comps) == 0 {
				t.Fatal("range partition", sg, at)
			}
			at = sg.end
			if sg.plain <= 0 {
				continue
			}
			count++
			t1 := newRGTouch()
			m.touch(sg.out, sg.out+1, t1, 0)
			t2 := newRGTouch()
			m.touch(sg.out, sg.end, t2, 0)
			expected := cramReplayFixedUS + cramReplayPlainUS*float64(sg.plain) + cramReplayWireUS*float64(sg.end-sg.out)
			if t1.replay != expected || t2.replay != expected {
				t.Fatal("full decoded replay even for 1 byte", t1.replay, t2.replay, expected)
			}
			for _, id := range append(slices.Clone(m.head), sg.comps...) {
				if !t1.has(id) || !t2.has(id) {
					t.Fatal("whole native closure component", id)
				}
			}
			var logical int64
			for _, id := range t1.keys {
				logical += g.clen[id]
			}
			t.Logf("actual native model one-byte selected=%d/%d decoded=%d complete core dependency logical=%d replay_us=%.2f", sg.out, sg.end-sg.out, sg.plain, logical, t1.replay)
		}
		if at != size || count == 0 {
			t.Fatal("exact outer partition", at, size, count)
		}
	}
	ctx := context.Background()
	g, e := plan.rgBuild(ctx, policy("archive"))
	must(e)
	must(g.generate(ctx))
	n := 0
	for _, nd := range g.nodes {
		for _, o := range nd.opts {
			if o.rep != nil && o.rep.kind == repAnalyzeCRAM {
				verify(g, o.cramRead, nd.size)
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("actual new representation options")
	}
	g.close()
	if slices.Contains(plan.formatSnapshot().Features, cramRANSFeature) {
		t.Fatal("dry candidate raised feature")
	}
	g, e = keep.rgBuild(ctx, policy("mixed"))
	must(e)
	n = 0
	for _, nd := range g.nodes {
		if nd.cur != nil && nd.cur.Form == authFormRep {
			verify(g, nd.opts[nd.curOpt].cramRead, nd.size)
			n++
		}
	}
	if n != 2 {
		t.Fatal("actual kept authority options", n)
	}
	g.close()
	for _, profile := range []string{"archive", "mixed", "hot"} {
		r, e := plan.AuthorityOptimize(ctx, policy(profile))
		must(e)
		t.Logf("actual exact-read model profile=%s planned reps=%d CDC=%d component bytes=%d sparse=%g whole=%g", profile, r.Planned.Reps, r.Planned.CDC, r.Planned.ComponentBytes, r.Planned.SparseUS, r.Planned.WholeUS)
	}
	if slices.Contains(plan.formatSnapshot().Features, cramRANSFeature) {
		t.Fatal("dry plans raised feature")
	}
}
