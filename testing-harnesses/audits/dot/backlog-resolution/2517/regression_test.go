package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type sharePlan2517 struct {
	Place  int
	Native string
}
type shareReceipt2517 struct {
	Payload string
	Meta    []byte
}

func shareKey2517(m *protMeta) string {
	// Same domain and pack, coding geometry independent of total m for the common prefix rows.
	return fmt.Sprintf("%x-k%d-s%d-n%d-c%d-%x", m.id, m.g.k, m.g.slice, m.g.size, m.first, m.cols[m.first])
}
func shareDirs2517(root string, place int) (body, desc string) {
	x := filepath.Join(root, fmt.Sprint(place))
	return filepath.Join(x, "payload"), filepath.Join(x, "desc")
}
func shareCheck2517(m *protMeta, b []byte) error {
	if m.all || m.count != 1 || int64(len(b)) != m.g.colBytes(m.first) {
		return fmt.Errorf("unexpected exact domain column")
	}
	for j, d := range m.sums[m.first] {
		lo, hi := m.g.span(m.first, j)
		if sha256.Sum256(b[lo:hi]) != d {
			return fmt.Errorf("column digest")
		}
	}
	return nil
}
func shareWrite2517(path string, b []byte) error {
	tmp := path + ".stage"
	if e := writeFileSync(tmp, b); e != nil {
		return e
	}
	if e := os.Rename(tmp, path); e != nil {
		return e
	}
	return syncDir(filepath.Dir(path))
}
func sharePublish2517(root string, plan []sharePlan2517, cut int) (written int64, err error) {
	step := 0
	stop := func() {
		step++
		if cut == step {
			os.Exit(71)
		}
	}
	for _, e := range plan {
		fd, er := os.Open(e.Native)
		if er != nil {
			return written, er
		}
		st, er := fd.Stat()
		if er != nil {
			fd.Close()
			return written, er
		}
		m, er := readProtMeta(fd, st.Size())
		if er != nil {
			fd.Close()
			return written, er
		}
		b := make([]byte, m.g.colBytes(m.first))
		_, er = fd.ReadAt(b, m.g.metaLen(m.first, m.count, m.all))
		fd.Close()
		if er != nil {
			return written, er
		}
		if er = shareCheck2517(m, b); er != nil {
			return written, er
		}
		body, desc := shareDirs2517(root, e.Place)
		for _, d := range []string{body, desc} {
			if er = os.MkdirAll(d, 0755); er != nil {
				return written, er
			}
			if er = syncDir(filepath.Dir(d)); er != nil {
				return written, er
			}
		}
		key := shareKey2517(m)
		path := filepath.Join(body, key)
		if got, er := os.ReadFile(path); os.IsNotExist(er) {
			if er = shareWrite2517(path, b); er != nil {
				return written, er
			}
			written += int64(len(b))
		} else if er != nil || !bytes.Equal(got, b) {
			return written, fmt.Errorf("existing payload not the same verified column")
		}
		stop() // body durable and previously exact, before publishing reference
		r := shareReceipt2517{key, m.marshal()}
		data, er := json.Marshal(r)
		if er != nil {
			return written, er
		}
		name := fmt.Sprintf("m%d-c%d.json", m.g.m, m.first)
		if er = shareWrite2517(filepath.Join(desc, name), data); er != nil {
			return written, er
		}
		stop() // descriptor durable
	}
	return written, nil
}
func shareRead2517(root string, places, mWant int, loss map[int]bool, requireComplete bool) (*protReader, error) {
	r := &protReader{cache: map[[2]int][]byte{}}
	var all [][32]byte
	count := 0
	fail := func(e error) (*protReader, error) { r.close(); return nil, e }
	for i := 1; i <= places; i++ {
		if loss[i] {
			continue
		}
		body, desc := shareDirs2517(root, i)
		ents, e := os.ReadDir(desc)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return fail(e)
		}
		for _, ent := range ents {
			if !strings.HasPrefix(ent.Name(), fmt.Sprintf("m%d-", mWant)) || !strings.HasSuffix(ent.Name(), ".json") {
				continue
			}
			data, e := os.ReadFile(filepath.Join(desc, ent.Name()))
			if e != nil {
				return fail(e)
			}
			var q shareReceipt2517
			if e = json.Unmarshal(data, &q); e != nil {
				return fail(e)
			}
			m, e := parseProtMeta(q.Meta)
			if e != nil || m.g.m != mWant || m.all || m.count != 1 || q.Payload != shareKey2517(m) || ent.Name() != fmt.Sprintf("m%d-c%d.json", m.g.m, m.first) {
				return fail(fmt.Errorf("descriptor identity"))
			}
			if all == nil {
				r.g, r.id = m.g, hex.EncodeToString(m.id[:])
				all = m.cols
				r.src = make([][]protSource, len(all))
				r.sums = make([][][32]byte, len(all))
			} else if r.g != m.g || r.id != hex.EncodeToString(m.id[:]) || !slices.Equal(all, m.cols) {
				return fail(fmt.Errorf("inconsistent shape"))
			}
			if r.src[m.first] != nil {
				return fail(fmt.Errorf("duplicate ordinal"))
			}
			path := filepath.Join(body, q.Payload)
			b, e := os.ReadFile(path)
			if e != nil || shareCheck2517(m, b) != nil {
				return fail(fmt.Errorf("invalid payload"))
			}
			fd, e := os.Open(path)
			if e != nil {
				return fail(e)
			}
			r.files = append(r.files, fd)
			r.src[m.first] = []protSource{{fd, 0}}
			r.sums[m.first] = m.sums[m.first]
			count++
		}
	}
	if all == nil || count < r.g.k || requireComplete && count != r.g.k+r.g.m {
		return fail(fmt.Errorf("incomplete shape"))
	}
	return r, nil
}
func shareGC2517(root string, places int) (int, error) {
	// Test-only single-writer mark-before-sweep; any invalid descriptor or missing referenced
	// payload blocks all reclamation. Production would additionally need ownership locks.
	type remove struct{ path, dir string }
	var stale []remove
	for i := 1; i <= places; i++ {
		body, desc := shareDirs2517(root, i)
		ents, e := os.ReadDir(desc)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return 0, e
		}
		keep := map[string]bool{}
		for _, ent := range ents {
			if !strings.HasSuffix(ent.Name(), ".json") {
				continue
			}
			data, e := os.ReadFile(filepath.Join(desc, ent.Name()))
			if e != nil {
				return 0, e
			}
			var q shareReceipt2517
			if e = json.Unmarshal(data, &q); e != nil {
				return 0, e
			}
			m, e := parseProtMeta(q.Meta)
			if e != nil || q.Payload != shareKey2517(m) || ent.Name() != fmt.Sprintf("m%d-c%d.json", m.g.m, m.first) {
				return 0, fmt.Errorf("ambiguous descriptor")
			}
			b, e := os.ReadFile(filepath.Join(body, q.Payload))
			if e != nil || shareCheck2517(m, b) != nil {
				return 0, fmt.Errorf("unproved referenced payload")
			}
			keep[q.Payload] = true
		}
		entries, e := os.ReadDir(body)
		if e != nil {
			return 0, e
		}
		for _, ent := range entries {
			if !keep[ent.Name()] && !ent.IsDir() {
				stale = append(stale, remove{filepath.Join(body, ent.Name()), body})
			}
		}
	}
	for _, x := range stale {
		if e := os.Remove(x.path); e != nil {
			return 0, e
		}
		if e := syncDir(x.dir); e != nil {
			return 0, e
		}
	}
	return len(stale), nil
}
func TestBacklogSharedProtectionPayload2517(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if root := os.Getenv("ZS_SHARED_ROOT_2517"); root != "" {
		b, e := os.ReadFile(os.Getenv("ZS_SHARED_PLAN_2517"))
		must(e)
		var p []sharePlan2517
		must(json.Unmarshal(b, &p))
		cut, e := strconv.Atoi(os.Getenv("ZS_SHARED_CUT_2517"))
		must(e)
		_, e = sharePublish2517(root, p, cut)
		must(e)
		t.Fatal("cut not reached")
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner pin")
	}
	home := t.TempDir()
	s, e := OpenStore(filepath.Join(home, "store"))
	must(e)
	defer s.Close()
	must(s.CreateBucket("actual"))
	for i := 0; i < 2<<20; i += 65536 {
		_, e = s.PutObject("actual", fmt.Sprint(i), raw[i:i+65536], "", nil)
		must(e)
	}
	s.sealSegments()
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	_, e = s.repack(&rr, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 100, Layout: layoutLocality})
	must(e)
	st := s.packSnap()
	var pk packInfo
	for i, p := range st.packs {
		if !p.open && !st.isGone(uint32(i)) && p.size > pk.size {
			pk = p
		}
	}
	if pk.size < 1<<20 {
		t.Fatal("actual pack", pk.size)
	}
	want, e := os.ReadFile(pk.path)
	must(e)
	const places = 8
	p := &protPlaces{}
	for i := 0; i <= places; i++ {
		dir := filepath.Join(home, fmt.Sprintf("native-%d", i))
		must(os.MkdirAll(filepath.Join(dir, "tmp"), 0755))
		p.all = append(p.all, protPlace{dir: dir, group: fmt.Sprint(i), local: i == 0})
	}
	plans := map[int][]sharePlan2517{}
	actualBytes := map[int]int64{}
	for m := 1; m <= 2; m++ {
		g := protGeom{k: 4, m: m, slice: protDefaultSlice, size: pk.size}
		var stat protEncodeStats
		must(protEncodePack(pk.path, pk.id, g, false, p, nil, nil, &stat, map[int]bool{}))
		actualBytes[m] = stat.Written
		sets, e := scanProtSets(p)
		must(e)
		for _, ss := range sets[pk.id] {
			if !ss.is(g) {
				continue
			}
			for _, f := range ss.files {
				plans[m] = append(plans[m], sharePlan2517{f.place, filepath.Join(p.all[f.place].dir, f.name)})
			}
		}
		if len(plans[m]) != 4+m {
			t.Fatal("exact native plan", len(plans[m]))
		}
	}
	check := func(root string, m int, loss map[int]bool, complete bool) error {
		rd, e := shareRead2517(root, places, m, loss, complete)
		if e != nil {
			return e
		}
		defer rd.close()
		got := make([]byte, len(want))
		if _, e = rd.ReadAt(got, 0); e != nil {
			return e
		}
		if !bytes.Equal(got, want) {
			return fmt.Errorf("exact native reconstructed pack")
		}
		return nil
	}
	planPath := filepath.Join(home, "plan.json")
	b, e := json.Marshal(plans[2])
	must(e)
	must(writeFileSync(planPath, b))
	for _, cut := range []int{1, 2, 5, 6, 11, 12} {
		t.Run(fmt.Sprint(cut), func(t *testing.T) {
			root := t.TempDir()
			old, e := sharePublish2517(root, plans[1], 0)
			must(e)
			must(check(root, 1, nil, true))
			cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogSharedProtectionPayload2517$")
			cmd.Env = append(os.Environ(), "ZS_SHARED_ROOT_2517="+root, "ZS_SHARED_PLAN_2517="+planPath, "ZS_SHARED_CUT_2517="+fmt.Sprint(cut))
			if e = cmd.Run(); e == nil || cmd.ProcessState.ExitCode() != 71 {
				t.Fatal("actual cut", e)
			}
			must(check(root, 1, nil, true))
			e = check(root, 2, nil, true)
			if (e == nil) != (cut == 12) {
				t.Fatal("exact completeness at cut", cut, e)
			}
			extra, e := sharePublish2517(root, plans[2], 0)
			must(e)
			must(check(root, 2, nil, true))
			// Every two logical-domain omissions in the exact native new shape.
			for i := 1; i <= places; i++ {
				for j := i + 1; j <= places; j++ {
					must(check(root, 2, map[int]bool{i: true, j: true}, false))
				}
			}
			for i := 1; i <= places; i++ {
				_, d := shareDirs2517(root, i)
				ents, e := os.ReadDir(d)
				if os.IsNotExist(e) {
					continue
				}
				must(e)
				for _, x := range ents {
					if strings.HasPrefix(x.Name(), "m1-") {
						must(os.Remove(filepath.Join(d, x.Name())))
						must(syncDir(d))
					}
				}
			}
			n, e := shareGC2517(root, places)
			must(e)
			must(check(root, 2, nil, true))
			if n != 0 {
				t.Fatal("shared successor payload erroneously unreferenced", n)
			}
			t.Logf("cut=%d oldPayload=%d retryNewPayload=%d legacyOld=%d legacyNew=%d GC=%d exact two-loss cases=%d", cut, old, extra, actualBytes[1], actualBytes[2], n, places*(places-1)/2)
		})
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
