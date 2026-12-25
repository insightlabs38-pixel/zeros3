package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type host1130 struct {
	File    string
	HostSHA string `json:"host_sha"`
}
type state1130 struct {
	vol  string
	gen  uint64
	want string
	size int64
}

func measure1130(dir string) (int64, int64, error) {
	var logical, allocated int64
	e := filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		x, e := d.Info()
		if e != nil {
			return e
		}
		logical += x.Size()
		if st, ok := x.Sys().(*syscall.Stat_t); ok {
			allocated += st.Blocks * 512
		}
		return nil
	})
	return logical, allocated, e
}
func verifyVol1130(t *testing.T, s *Store, r state1130) {
	t.Helper()
	v, e := s.VolumeOpenReader(r.vol, r.gen)
	if e != nil {
		t.Fatal(e)
	}
	defer v.Close()
	if v.Size() != r.size {
		t.Fatal("volume size", v.Size(), r.size)
	}
	h := sha256.New()
	b := make([]byte, 64<<10)
	for at := int64(0); at < r.size; {
		n := int(min(int64(len(b)), r.size-at))
		k, e := v.ReadAt(b[:n], at)
		if k != n || e != nil && e != io.EOF {
			t.Fatal("volume read", e)
		}
		h.Write(b[:k])
		at += int64(k)
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != r.want {
		t.Fatalf("volume independent expected digest %s", r.want)
	}
}
func verifyObject1130(t *testing.T, s *Store, key, want string) {
	t.Helper()
	e, sm, err := s.headServed("b", key)
	if err != nil {
		t.Fatal(err)
	}
	r := s.openServedReader(sm, byteRange{0, e.size - 1})
	defer r.close()
	h := sha256.New()
	for {
		b, err := r.next()
		h.Write(b)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != want {
		t.Fatal("object bytes", key)
	}
}
func TestBacklogQcowOwner1130(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1130_ROOT")
	q := filepath.Join(root, "qcowowner1130-study", "fixtures")
	type img struct {
		path, sha string
		chain     bool
	}
	type group struct {
		name           string
		capture, hosts []img
		states         map[string]state1130
	}
	owner := group{name: "actual-owner-qemu", states: map[string]state1130{}}
	for _, r := range []struct{ n, h string }{{"base.qcow2", "76688d0ac7da875367882673ba63528e8991b51677042264b9af636d71fadc5e"}, {"over.qcow2", "8350ac35bd646548913ea8a1571892601b5daa15c89fe1c7fa409b093a5ba6f6"}, {"v2.qcow2", "41a7e34d2a0f666f36d7de7ebda998b1aa20b18a56e27da6b760f64c8a0aa6fb"}, {"zstd.qcow2", "597f8981c79b7c0340e56d4550dec3bd15ffebf7dc19d24d07bf75fefd64dca4"}} {
		x := img{filepath.Join(q, r.n), r.h, r.n == "over.qcow2"}
		owner.hosts = append(owner.hosts, x)
		if r.n != "base.qcow2" {
			owner.capture = append(owner.capture, x)
		}
	}
	// Independent QEMU-exported expected guest state digests from owner's pinned states.txt.
	data, e := os.ReadFile(filepath.Join(q, "states.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		var key, sha string
		var size int64
		if _, e = fmt.Sscanf(line, "%s %s %d", &key, &sha, &size); e != nil {
			t.Fatal(e)
		}
		owner.states[key] = state1130{want: sha, size: size}
	}
	ctl := group{name: "controlled-eight-encoders", states: map[string]state1130{}}
	raw, e := os.ReadFile("/tmp/zs-imageformats1088/ext2.raw")
	if e != nil {
		t.Fatal(e)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80" {
		t.Fatal("independent raw guest hash")
	}
	for _, z := range []struct{ receipt, dir string }{{"qcowcompressed1090-study", "/tmp/zs-qcow1090-corpus"}, {"qcowgo1096-study", "/tmp/zs-qcowgo1096-corpus"}} {
		r, e := os.ReadFile(filepath.Join(root, z.receipt, "receipts.json"))
		if e != nil {
			t.Fatal(e)
		}
		var a []host1130
		if e = json.Unmarshal(r, &a); e != nil {
			t.Fatal(e)
		}
		for _, x := range a {
			im := img{filepath.Join(z.dir, x.File), x.HostSHA, false}
			ctl.capture = append(ctl.capture, im)
			ctl.hosts = append(ctl.hosts, im)
			ctl.states[strings.TrimSuffix(x.File, ".qcow2")+":"] = state1130{want: fmt.Sprintf("%x", sha256.Sum256(raw)), size: int64(len(raw))}
		}
	}
	for _, g := range []group{owner, ctl} {
		for _, original := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/original=%t", g.name, original), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				byName := map[string]img{}
				for _, h := range g.hosts {
					b, e := os.ReadFile(h.path)
					if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != h.sha {
						t.Fatal("host source pin", h.path, e)
					}
					byName[filepath.Base(h.path)] = h
					if !original {
						if _, e = s.PutObject("b", filepath.Base(h.path), b, "", nil); e != nil {
							t.Fatal(e)
						}
					}
				}
				var states []state1130
				var origins []*ImageOriginal
				at := time.Now()
				for _, im := range g.capture {
					r, e := imgCapture(imgLocal{s: s}, im.path, ImageCapture{Format: "qcow2", Chain: im.chain, Original: original, Verify: true})
					if e != nil {
						t.Fatalf("capture %s: %v", im.path, e)
					}
					for _, st := range r.States {
						k := strings.TrimSuffix(st.Note.File, ".qcow2") + ":"
						if st.Note.Snapshot != nil {
							k += st.Note.Snapshot.Name
						}
						want, ok := g.states[k]
						if !ok {
							t.Fatal("unknown independent state", k)
						}
						want.vol, want.gen = r.Volume, st.Generation
						states = append(states, want)
						verifyVol1130(t, s, want)
					}
					origins = append(origins, r.Originals...)
				}
				elapsed := time.Since(at)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				if _, e = compactStore(dir, defaultCompactOptions()); e != nil {
					t.Fatal(e)
				}
				before, allocBefore, e := measure1130(dir)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = repackStore(dir, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 90, Compress: true, Recompress: true, KeepUnchanged: true, MinBenefit: .01}); e != nil {
					t.Fatal(e)
				}
				after, allocAfter, e := measure1130(dir)
				if e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				for _, st := range states {
					verifyVol1130(t, s, st)
				}
				var rebuilt, cloned, written int64
				found := map[string]bool{}
				if original {
					for _, o := range origins {
						name := o.Note.File
						h, ok := byName[name]
						if !ok {
							t.Fatal("original identity", name)
						}
						out, e := os.CreateTemp(t.TempDir(), "restored-")
						if e != nil {
							t.Fatal(e)
						}
						_, e = imgRestoreOriginal(imgLocal{s: s}, o.Volume, o.Generation, out)
						if e != nil {
							out.Close()
							t.Fatal(e)
						}
						if _, e = out.Seek(0, io.SeekStart); e != nil {
							t.Fatal(e)
						}
						v := sha256.New()
						if _, e = io.Copy(v, out); e != nil {
							t.Fatal(e)
						}
						out.Close()
						if fmt.Sprintf("%x", v.Sum(nil)) != h.sha {
							t.Fatal("exact original host", name)
						}
						found[name] = true
						rebuilt += o.Note.Clusters
						cloned += o.Cloned
						written += o.Written
						t.Logf("qcow1130_original group=%s name=%s rebuilt_clusters=%d cloned=%d written=%d", g.name, name, o.Note.Clusters, o.Cloned, o.Written)
					}
				} else {
					for name, h := range byName {
						verifyObject1130(t, s, name, h.sha)
						found[name] = true
					}
				}
				if len(found) != len(byName) || len(states) != len(g.states) {
					t.Fatal("complete original/state set", len(found), len(states), len(g.states))
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("native deep", v, e)
				}
				t.Logf("qcow1130 group=%s preserve_native=%t guest_states=%d original_files=%d before_bytes=%d after_bytes=%d before_fs_alloc=%d after_fs_alloc=%d rebuilt_clusters=%d cloned=%d written=%d capture_wall=%d", g.name, original, len(states), len(found), before, after, allocBefore, allocAfter, rebuilt, cloned, written, elapsed.Nanoseconds())
			})
		}
	}
}
