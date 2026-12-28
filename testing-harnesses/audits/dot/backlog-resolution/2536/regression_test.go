package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogClassMaxData2536(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if v := os.Getenv("ZS_WIDTH_2536"); v != "" {
		var a []string
		must(json.Unmarshal([]byte(v), &a))
		runProtect(a)
		return
	}
	if os.Getenv("ZS_GROUP_PROMISE_2529") != "" {
		testPriorGroup2536(t)
		return
	}
	t.Run("prior-groups", testPriorGroup2536)
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner pin")
	}
	sift, e := os.ReadFile("/tmp/zs-resume/studies/2337/fixtures/base.bin")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(sift)) != "14a29b145a50cd62bf2b184d88dc7180604dadbb0208fb183ea0e2bf7654ad72" {
		t.Fatal("SIFT pin")
	}
	home := t.TempDir()
	root := filepath.Join(home, "store")
	s, e := OpenStore(root)
	must(e)
	must(s.Close())
	var ds []string
	for i := 0; i < 8; i++ {
		d := filepath.Join(home, fmt.Sprintf("d-%d", i))
		must(os.Mkdir(d, 0700))
		ds = append(ds, fmt.Sprintf("%d=%s", i/2, d))
	}
	must(protectInit(root, protInitOptions{K: 6, M: 2, Domains: ds, SharedDevice: true}))
	cfg, e := readProtectConfig(root)
	must(e)
	changed := 0
	for _, size := range []int64{1 << 20, 2 << 20, 4 << 20, 8 << 20} {
		normal := cfg.geomFor(size, cfg.base())
		narrow := cfg.geomFor(size, protNeed{m: 2, maxData: 4})
		if normal.k > narrow.k {
			changed++
		}
		if narrow.k > 4 || narrow.m != normal.m || cfg.tolerates(narrow) < cfg.tolerates(normal) {
			t.Fatal("geometry promise", normal, narrow)
		}
	}
	if changed == 0 {
		t.Fatal("no real allocation-optimal geometry narrowed")
	}
	for a := 0; a <= protMaxData; a++ {
		for b := 0; b <= protMaxData; b++ {
			want := min(a, b)
			if a == 0 || b == 0 {
				want = max(a, b)
			}
			x := protNeed{m: 1, groups: 1, maxData: a}
			y := protNeed{m: 2, groups: 2, maxData: b}
			z := x.join(y)
			if z.maxData != want || z.m != 2 || z.groups != 2 || z != y.join(x) {
				t.Fatal("strongest join", a, b, z)
			}
		}
	}
	s, e = OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	for _, b := range []string{"normal", "narrow", "overlap"} {
		must(s.CreateBucket(b))
	}
	for _, f := range []struct {
		bucket string
		b      []byte
	}{{"normal", raw[:4<<20]}, {"narrow", sift[:4<<20]}} {
		for j := 0; j < len(f.b); j += 65536 {
			_, e = s.PutObject(f.bucket, fmt.Sprint(j), f.b[j:j+65536], "", nil)
			must(e)
		}
	}
	_, e = s.PutObject("overlap", "shared", sift[:65536], "", nil)
	must(e)
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	_, e = s.repack(&rr, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100, Compress: false, Layout: layoutLocality})
	must(e)
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	must(s.Close())
	args, _ := json.Marshal([]string{"class", "-store", root, "-root", "bucket:narrow", "-m", "2", "-groups", "1", "-max-data", "4"})
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogClassMaxData2536$")
	cmd.Env = append(os.Environ(), "ZS_WIDTH_2536="+string(args))
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	cfg, e = protectSetClass(root, protClass{Root: "bucket:overlap", M: 2, MaxData: 3}, false)
	must(e)
	if cfg.metaGeom(4<<20).k > 3 {
		t.Fatal("metadata width strongest join")
	}
	if cfg.FormatVersion != protWidthClassVersion || cfg.Base != 2 {
		t.Fatal("new version fence", cfg)
	}
	old, e := os.ReadFile(filepath.Join(root, protConfigName))
	must(e)
	for _, q := range []protClass{{Root: "bucket:narrow", M: 2, MaxData: -1}, {Root: "bucket:narrow", M: 2, MaxData: protMaxData + 1}, {Root: "bucket:narrow", M: 0, MaxData: 4}} {
		if _, e = protectSetClass(root, q, false); e == nil {
			t.Fatal("bad width accepted", q)
		}
		b, e := os.ReadFile(filepath.Join(root, protConfigName))
		must(e)
		if !bytes.Equal(old, b) {
			t.Fatal("bad width changed config")
		}
	}
	for _, ver := range []int{protClassVersion, protGroupClassVersion} {
		bad := *cfg
		bad.FormatVersion = ver
		if bad.validate() == nil {
			t.Fatal("old config version accepts explicit width")
		}
	}
	s, e = OpenStore(root)
	must(e)
	cls, e := s.protClassify(cfg)
	must(e)
	if !cls.complete {
		t.Fatal(cls.why)
	}
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	cl, e := s.protClassify(cfg)
	must(e)
	rec := readProtClassRecord(root)
	if rec == nil || !rec.Complete || len(rec.MaxData) == 0 {
		t.Fatal("missing width assignment")
	}
	rc, e := s.protectCommitments(context.Background(), true)
	must(e)
	if !rc.Complete || len(rc.Roots) != 2 {
		t.Fatal(rc)
	}
	for _, st := range rc.Roots {
		if !st.Met || st.MaxData == 0 || !strings.Contains(st.Survives, "data columns") {
			t.Fatal("honest width receipt", st)
		}
	}
	status, e := protectStatus(root)
	must(e)
	if status.Covered != status.Packs || len(status.Classes) != 2 {
		t.Fatal("width status", status)
	}
	p, e := openProtPlaces(root, cfg, false)
	must(e)
	defer p.close()
	sets, e := scanProtSets(p)
	must(e)
	normal, narrow, shared, restores := 0, 0, 0, 0
	snap := s.packSnap()
	for i, pk := range snap.packs {
		if pk.open || snap.isGone(uint32(i)) {
			continue
		}
		n := cl.need(cfg, pk.id)
		var chosen *protSet
		for _, ps := range sets[pk.id] {
			g := protGeom{k: ps.k, m: ps.m, slice: ps.slice, size: pk.size}
			if n.meets(g, false) && ps.complete(g, p, false) && ps.spread(ps.columns(g, p), p) >= max(1, n.groups) {
				chosen = ps
				break
			}
		}
		if chosen == nil {
			t.Fatal("pack width coverage", pk.id, n)
		}
		if n.maxData == 0 {
			normal++
			continue
		}
		narrow++
		if n.maxData == 3 {
			shared++
		}
		if chosen.k > n.maxData || rec.MaxData[pk.id] != n.maxData {
			t.Fatal("strongest physical shape", chosen.k, n, rec.MaxData[pk.id])
		}
		want, e := os.ReadFile(pk.path)
		must(e)
		for g := 0; g < 4; g++ {
			copySet := *chosen
			copySet.files = nil
			for _, f := range chosen.files {
				if p.all[f.place].group != fmt.Sprint(g) {
					copySet.files = append(copySet.files, f)
				}
			}
			rd, e := openProtSet(&copySet, p, "")
			must(e)
			buf := make([]byte, len(want))
			_, e = rd.ReadAt(buf, 0)
			must(e)
			rd.close()
			if !bytes.Equal(buf, want) {
				t.Fatal("exact one-group reconstruction")
			}
			restores++
		}
	}
	if normal == 0 || narrow == 0 || shared == 0 {
		t.Fatal("actual scope separation and shared promise", normal, narrow, shared)
	}
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	cfg, e = readProtectConfig(root)
	must(e)
	if cfg.FormatVersion != protWidthClassVersion {
		t.Fatal("reopen loses width")
	}
	cfg, e = protectSetClass(root, protClass{Root: "bucket:overlap"}, true)
	must(e)
	if cfg.FormatVersion != protWidthClassVersion {
		t.Fatal("remaining width lost")
	}
	cfg, e = protectSetClass(root, protClass{Root: "bucket:narrow", M: 2, Groups: 1}, false)
	must(e)
	if cfg.FormatVersion != protGroupClassVersion {
		t.Fatal("V5 group downgrade", cfg)
	}
	cfg, e = protectSetClass(root, protClass{Root: "bucket:narrow", M: 2}, false)
	must(e)
	if cfg.FormatVersion != protClassVersion {
		t.Fatal("V4 downgrade", cfg)
	}
	cfg, e = protectSetClass(root, protClass{Root: "bucket:narrow"}, true)
	must(e)
	if cfg.FormatVersion != 2 {
		t.Fatal("base downgrade", cfg)
	}
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual repair width class normal packs=%d limited packs=%d shared stricter width=%d exact group restoration=%d V6/V5/V4/base", normal, narrow, shared, restores)
}

func testPriorGroup2536(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if a := os.Getenv("ZS_GROUP_PROMISE_2529"); a != "" {
		var args []string
		must(json.Unmarshal([]byte(a), &args))
		runProtect(args)
		return
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("source")
	}
	home := t.TempDir()
	root := filepath.Join(home, "store")
	s, e := OpenStore(root)
	must(e)
	must(s.Close())
	var ds []string
	for i := 0; i < 8; i++ {
		d := filepath.Join(home, fmt.Sprintf("domain-%d", i))
		must(os.Mkdir(d, 0700))
		ds = append(ds, fmt.Sprintf("%d=%s", i/2, d))
	}
	must(protectInit(root, protInitOptions{K: 4, M: 2, Domains: ds, SharedDevice: true}))
	cfg, e := readProtectConfig(root)
	must(e)
	if cfg.tolerates(protGeom{k: 4, m: 2}) != 1 || cfg.classGroupDataLimit(2, 2) != 2 {
		t.Fatal("group precise bound")
	}
	if cfg.classGroupDataLimit(2, 1) != 4 {
		t.Fatal("ordinary class geometry changed")
	}
	s, e = OpenStore(root)
	must(e)
	defer func() { s.Close() }()
	for i, b := range []string{"normal", "strong"} {
		must(s.CreateBucket(b))
		for j := 0; j < 24; j++ {
			at := (i * 3 << 20) + j*65536
			_, e = s.PutObject(b, fmt.Sprint(j), raw[at:at+65536], "", nil)
			must(e)
		}
	}
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	_, e = s.repack(&rr, repackOptions{TargetBytes: 256 << 10, MaxLivePercent: 100, Compress: true, Recompress: true, Layout: layoutLocality})
	must(e)
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	must(s.Close())
	cmdline := []string{"class", "-store", root, "-root", "bucket:strong", "-m", "2", "-groups", "2"}
	arg, e := json.Marshal(cmdline)
	must(e)
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogClassMaxData2536$")
	cmd.Env = append(os.Environ(), "ZS_GROUP_PROMISE_2529="+string(arg))
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal("actual CLI group promise", e, string(out))
	}
	cfg, e = readProtectConfig(root)
	must(e)
	if cfg.FormatVersion != protGroupClassVersion || cfg.Base != 2 || len(cfg.Classes) != 1 || cfg.Classes[0].Groups != 2 {
		t.Fatal("explicit compatibility fence", cfg)
	}
	prev, e := os.ReadFile(filepath.Join(root, protConfigName))
	must(e)
	for _, cl := range []protClass{{Root: "bucket:strong", M: 2, Groups: 3}, {Root: "bucket:strong", M: 2, Groups: -1}, {Root: "bucket:strong", M: 0, Groups: 1}} {
		if _, e = protectSetClass(root, cl, false); e == nil {
			t.Fatal("invalid group requirement", cl)
		}
		got, e := os.ReadFile(filepath.Join(root, protConfigName))
		must(e)
		if !bytes.Equal(prev, got) {
			t.Fatal("invalid class altered config")
		}
	}
	bad := *cfg
	bad.FormatVersion = protClassVersion
	if e = bad.validate(); e == nil {
		t.Fatal("old version accepts unknown guarantee")
	}
	s, e = OpenStore(root)
	must(e)
	cl, e := s.protClassify(cfg)
	must(e)
	if !cl.complete {
		t.Fatal(cl.why)
	}
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	rec := readProtClassRecord(root)
	if rec == nil || !rec.Complete || len(rec.Groups) == 0 {
		t.Fatal("actual class assignment groups")
	}
	rc, e := s.protectCommitments(context.Background(), true)
	must(e)
	if !rc.Complete || len(rc.Roots) != 1 || rc.Roots[0].Groups != 2 || !rc.Roots[0].Met || !strings.Contains(rc.Roots[0].Survives, "(2 declared groups)") {
		t.Fatal("explicit deep receipt", rc)
	}
	status, e := protectStatus(root)
	must(e)
	if len(status.Classes) != 1 || status.Classes[0].Groups != 2 || status.Covered != status.Packs {
		t.Fatal("status requested explicit groups", status)
	}
	p, e := openProtPlaces(root, cfg, false)
	must(e)
	defer p.close()
	sets, e := scanProtSets(p)
	must(e)
	snap := s.packSnap()
	strong, base, restores := 0, 0, 0
	for i, pk := range snap.packs {
		if pk.open || snap.isGone(uint32(i)) {
			continue
		}
		n := cl.need(cfg, pk.id)
		want, e := os.ReadFile(pk.path)
		must(e)
		var chosen *protSet
		for _, ss := range sets[pk.id] {
			g := protGeom{k: ss.k, m: ss.m, slice: ss.slice, size: pk.size}
			if n.meets(g, false) && ss.complete(g, p, false) && ss.spread(ss.columns(g, p), p) >= max(1, n.groups) {
				chosen = ss
				break
			}
		}
		if chosen == nil {
			t.Fatal("actual declared promise unavailable", pk.id)
		}
		if n.groups != 2 {
			base++
			continue
		}
		strong++
		if chosen.k > 2 || rec.Groups[pk.id] != 2 {
			t.Fatal("actual stronger shape and persisted assignment")
		}
		for a := 0; a < 4; a++ {
			for b := a + 1; b < 4; b++ {
				q := *chosen
				q.files = nil
				for _, f := range chosen.files {
					g := p.all[f.place].group
					if g != fmt.Sprint(a) && g != fmt.Sprint(b) {
						q.files = append(q.files, f)
					}
				}
				rd, e := openProtSet(&q, p, "")
				must(e)
				buf := make([]byte, len(want))
				_, e = rd.ReadAt(buf, 0)
				must(e)
				if !bytes.Equal(buf, want) {
					t.Fatal("actual two declared group omissions", a, b)
				}
				rd.close()
				restores++
			}
		}
	}
	if strong == 0 || base == 0 {
		t.Fatal("actual distinct packs", strong, base)
	}
	var degradedPaths []string
	for _, d := range ds[2:] {
		_, path, ok := strings.Cut(d, "=")
		if !ok {
			t.Fatal("domain path")
		}
		degradedPaths = append(degradedPaths, path)
	}
	restored := filepath.Join(home, "restored")
	_, verified, e := protectRestore(context.Background(), degradedPaths, cfg.Set, restored)
	must(e)
	if !verified.OK() {
		t.Fatal(verified.Issues)
	}
	recovered, e := OpenStoreShared(restored)
	must(e)
	for i, b := range []string{"normal", "strong"} {
		for j := 0; j < 24; j++ {
			off := (i * 3 << 20) + j*65536
			_, body, e := recovered.GetObject(b, fmt.Sprint(j))
			must(e)
			if !bytes.Equal(body, raw[off:off+65536]) {
				t.Fatal("full actual one-group restore")
			}
		}
	}
	must(recovered.Close())

	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	cfg, e = readProtectConfig(root)
	must(e)
	if cfg.FormatVersion != protGroupClassVersion {
		t.Fatal("reopen lost fence")
	}
	cfg, e = protectSetClass(root, protClass{Root: "bucket:strong", M: 2}, false)
	must(e)
	if cfg.FormatVersion != protClassVersion || cfg.Classes[0].Groups != 0 {
		t.Fatal("ordinary V4 downgrade", cfg)
	}
	_, e = s.protectSync(context.Background(), 0, nil, nil)
	must(e)
	cfg, e = protectSetClass(root, protClass{Root: "bucket:strong"}, true)
	must(e)
	if cfg.FormatVersion != 2 || len(cfg.Classes) != 0 {
		t.Fatal("ordinary base version restore", cfg)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual explicit two-group packs=%d base packs=%d exact two-group loss recoveries=%d V5/V4/base transitions", strong, base, restores)
}
