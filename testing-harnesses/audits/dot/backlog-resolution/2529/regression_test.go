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

func TestBacklogExplicitGroupPromise2529(t *testing.T) {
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
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogExplicitGroupPromise2529$")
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
