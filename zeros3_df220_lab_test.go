//go:build df220lab

package main

// DF220 lab: rebuilt blobs of superseded releases kept or not (same host, interleaved), and the cost of artifact graphs.
// go test -tags df220lab -run '^TestDF220Lab' -v -timeout 2h .   (DF220_LAB_PROFILE=file writes a CPU profile of one rebuild)

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// df220Corpus is up to most bytes of the files below dir, in order of their names, as a tar file; files whose index is in edit
// get a line more and a later time.
func df220Corpus(t *testing.T, dir string, most int64, at time.Time, edit func(i int) bool) []byte {
	t.Helper()
	var names []string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			names = append(names, p)
		}
		return nil
	})
	slices.Sort(names)
	var b bytes.Buffer
	w := tar.NewWriter(&b)
	total := int64(0)
	for i, p := range names {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		mt := at
		if edit != nil && edit(i) {
			data = append(data, fmt.Sprintf("\n// changed %d\n", i)...)
			mt = at.Add(time.Hour)
		}
		if total += int64(len(data)); total > most {
			break
		}
		mustOK(t, w.WriteHeader(&tar.Header{Name: strings.TrimPrefix(p, "/"), Typeflag: tar.TypeReg, Mode: 0o644, Size: int64(len(data)), ModTime: mt}))
		_, err = w.Write(data)
		mustOK(t, err)
	}
	mustOK(t, w.Close())
	return b.Bytes()
}

// df220Gzip is a layer as docker's builder compresses it: DF174's model of Go's compressor at level 6 (as df198Gzip). Go 1.27's own
// compress/gzip at the default level is not reproduced within a tenth on these corpora (df220StdGzip), so DF198 keeps such blobs.
func df220Gzip(t *testing.T, p []byte) []byte { return df198Gzip(t, p) }

func df220StdGzip(t *testing.T, p []byte) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	_, err := z.Write(p)
	mustOK(t, err)
	mustOK(t, z.Close())
	return b.Bytes()
}

func df220Make(t *testing.T, plain []byte, arch string) (im df198Image) {
	t.Helper()
	z := df220Gzip(t, plain)
	type desc = map[string]any
	im.plain, im.layers = [][]byte{plain}, [][]byte{z}
	im.config, _ = json.Marshal(desc{"architecture": arch, "os": "linux", "rootfs": desc{"type": "layers", "diff_ids": []string{df198Sum(plain)}}})
	im.manifest, _ = json.Marshal(desc{"schemaVersion": 2, "mediaType": ociImageType,
		"layers": []desc{{"mediaType": df198GzipType, "digest": df198Sum(z), "size": len(z)}},
		"config": desc{"mediaType": "application/vnd.oci.image.config.v1+json", "digest": df198Sum(im.config), "size": len(im.config)}})
	return im
}

func df220CPU() time.Duration {
	var u syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func df220Du(dir string) (n int64) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if fi, err := d.Info(); err == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}

// get reads a blob from the registry and returns its bytes' digest, or of the range.
func df220Get(t *testing.T, r *df198Reg, path, rng string) [32]byte {
	q, _ := http.NewRequest("GET", r.http.URL+path, nil)
	if rng != "" {
		q.Header.Set("Range", rng)
	}
	resp, err := http.DefaultClient.Do(q)
	mustOK(t, err)
	defer resp.Body.Close()
	h := sha256.New()
	_, err = io.Copy(h, resp.Body)
	mustOK(t, err)
	if resp.StatusCode/100 != 2 {
		t.Fatalf("%s: %d", path, resp.StatusCode)
	}
	return [32]byte(h.Sum(nil))
}

// TestDF220LabRebuild: a superseded release pulled again, resumed by Range and pulled by two clients at once, with and without the
// rebuilt blob kept. Corpora: the Go toolchain's sources (text) and its compiled packages (binary, the holdout).
func TestDF220LabRebuild(t *testing.T) {
	root := runtime.GOROOT()
	for _, cs := range []struct{ name, dir string }{{"src", filepath.Join(root, "src")}, {"pkg", filepath.Join(root, "pkg")}} {
		at := time.Unix(1700000000, 0)
		p1 := df220Corpus(t, cs.dir, 64<<20, at, nil)
		p2 := df220Corpus(t, cs.dir, 64<<20, at, func(i int) bool { return i%97 == 5 })
		v1, v2 := df220Make(t, p1, "amd64"), df220Make(t, p2, "amd64")
		r := df198New(t, func(c *ociConfig) { c.CacheBytes, c.RawReleases = 4<<30, 1 })
		r.push("app", "v1", v1)
		r.settle()
		r.push("app", "v2", v2)
		r.settle()
		if r.has(ociBlobDir, v1.layers[0]) || !r.has(ociReplayDir, v1.layers[0]) {
			t.Fatalf("v1's blob should be superseded: blob %v recipe %v kept %v; %+v", r.has(ociBlobDir, v1.layers[0]), r.has(ociReplayDir, v1.layers[0]), r.has(ociKeptDir, v1.layers[0]), r.c.stats)
		}
		z := v1.layers[0]
		path, want := "/v2/app/blobs/"+df198Sum(z), sha256.Sum256(z)
		t.Logf("%s: layer %.1f MB, blob %.1f MB", cs.name, float64(len(p1))/1e6, float64(len(z))/1e6)
		if f := os.Getenv("DF220_LAB_PROFILE"); f != "" && cs.name == "src" {
			out, err := os.Create(f)
			mustOK(t, err)
			pprof.StartCPUProfile(out)
			ociKeepRebuilt = false
			df220Get(t, r, path, "")
			pprof.StopCPUProfile()
			out.Close()
		}
		for round, keep := range []bool{false, true, false, true} {
			ociKeepRebuilt = keep
			r.cfg.Dir = t.TempDir() // a host that has seen nothing
			r.open()
			r.c.workers = 4
			// The client's chunk cache is filled by one pull of the newer release, as on a host that runs it.
			df220Get(t, r, "/v2/app/blobs/"+df198Sum(v2.layers[0]), "")
			step := func(what string, f func()) {
				t0, c0, rb := time.Now(), df220CPU(), r.c.stats.Rebuilt
				f()
				d := time.Since(t0)
				fmt.Printf("DF220LAB rebuild corpus=%s round=%d keep=%v step=%s wall_s=%.2f cpu_s=%.2f rebuilt=%d MBps=%.1f\n", cs.name, round, keep, what,
					d.Seconds(), (df220CPU() - c0).Seconds(), r.c.stats.Rebuilt-rb, float64(len(z))/1e6/d.Seconds())
			}
			step("first", func() {
				if df220Get(t, r, path, "") != want {
					t.Fatal("first pull")
				}
			})
			step("again", func() {
				if df220Get(t, r, path, "") != want {
					t.Fatal("second pull")
				}
			})
			half := len(z) / 2
			step("resume", func() {
				if df220Get(t, r, path, fmt.Sprintf("bytes=%d-", half)) != sha256.Sum256(z[half:]) {
					t.Fatal("resumed pull")
				}
			})
			r.cfg.Dir = t.TempDir()
			r.open()
			r.c.workers = 4
			df220Get(t, r, "/v2/app/blobs/"+df198Sum(v2.layers[0]), "")
			step("two-cold", func() {
				var wg sync.WaitGroup
				for range 2 {
					wg.Go(func() {
						if df220Get(t, r, path, "") != want {
							t.Error("concurrent pull")
						}
					})
				}
				wg.Wait()
			})
		}
		ociKeepRebuilt = true
	}
}

// TestDF220LabGraph: three releases of an image of two platforms, each with a signature, an SBOM and a signature of the SBOM.
// What the store keeps, what the referrers API and a layout of one platform cost, and the exact round trip of the whole graph.
func TestDF220LabGraph(t *testing.T) {
	root := runtime.GOROOT()
	r := df198New(t, func(c *ociConfig) { c.CacheBytes, c.RawReleases, c.Settle = 4<<30, 1, true })
	at := time.Unix(1700000000, 0)
	logical := int64(0)
	var subjects [][]byte
	for rel := range 3 {
		edit := func(i int) bool { return rel > 0 && i%(53+rel) == 3 }
		var ims []df198Image
		for _, arch := range []string{"amd64", "arm64"} {
			src := df220Corpus(t, filepath.Join(root, "src"), 24<<20, at, edit)
			bin := df220Corpus(t, filepath.Join(root, "pkg/tool"), 16<<20, at, func(i int) bool { return arch == "arm64" && i%3 == 0 || edit(i) })
			im := df220Make(t, append(src[:len(src)-1024], bin...), arch) // one tar of both
			ims = append(ims, im)
			r.push("app", df198Sum(im.manifest), im)
			logical += int64(len(im.manifest) + len(im.config) + len(im.layers[0]))
		}
		type desc = map[string]any
		var ms []desc
		for i, im := range ims {
			ms = append(ms, desc{"mediaType": ociImageType, "digest": df198Sum(im.manifest), "size": len(im.manifest), "platform": desc{"os": "linux", "architecture": []string{"amd64", "arm64"}[i]}})
		}
		ix, _ := json.Marshal(desc{"schemaVersion": 2, "mediaType": ociIndexType, "manifests": ms})
		r.want(201, "PUT", fmt.Sprintf("/v2/app/manifests/v%d", rel+1), ix, "Content-Type", ociIndexType)
		r.settle()
		logical += int64(len(ix))
		var sbom bytes.Buffer
		for i := range 4000 {
			fmt.Fprintf(&sbom, `{"name":"pkg%d","versionInfo":"1.%d.%d","checksum":"%x"},`, i, rel, i, sha256.Sum256([]byte{byte(i), byte(rel)}))
		}
		sig := df220Artifact(t, r, "app", ix, "application/vnd.dev.cosign.artifact.sig.v1+json", fmt.Appendf(nil, "signature %d", rel), "")
		sb := df220Artifact(t, r, "app", ix, "application/spdx+json", sbom.Bytes(), "")
		ss := df220Artifact(t, r, "app", sb, "application/vnd.dev.cosign.artifact.sig.v1+json", fmt.Appendf(nil, "sbom signature %d", rel), "")
		logical += int64(len(sig) + len(sb) + len(ss) + sbom.Len() + 2*len("{}") + 40)
		subjects = append(subjects, ix)
		t0 := time.Now()
		got, _ := df220Referrers(t, r, "app", ix, "")
		fmt.Printf("DF220LAB graph release=%d referrers=%d referrers_ms=%.1f logical_MB=%.1f\n", rel+1, len(got), float64(time.Since(t0).Microseconds())/1e3, float64(logical)/1e6)
	}
	for pass := range 3 {
		_, err := r.s.maintainOnline(t.Context(), MaintOptions{GC: true, Repack: true, RecompressRaw: true, MaxLivePercent: 90, TargetBytes: 64 << 20, Compress: true})
		mustOK(t, err)
		var parts []string
		ents, _ := os.ReadDir(r.s.root)
		for _, e := range ents {
			if n := df220Du(filepath.Join(r.s.root, e.Name())); n > 1<<20 {
				parts = append(parts, fmt.Sprintf("%s=%.1f", e.Name(), float64(n)/1e6))
			}
		}
		fmt.Printf("DF220LAB graph pass=%d store_MB=%.1f logical_MB=%.1f %s\n", pass, float64(df220Du(r.s.root))/1e6, float64(logical)/1e6, strings.Join(parts, " "))
	}

	for _, mode := range []struct {
		name string
		opt  ociPull
	}{{"all", ociPull{}}, {"all+referrers", ociPull{referrers: true}}, {"arm64", ociPull{platform: &ociPlatformDesc{OS: "linux", Architecture: "arm64"}}},
		{"arm64+referrers", ociPull{platform: &ociPlatformDesc{OS: "linux", Architecture: "arm64"}, referrers: true}}} {
		for _, rel := range []string{"v3", "v1"} { // the newest, which keeps its blobs, and a superseded one, rebuilt
			r.cfg.Dir = t.TempDir()
			r.open()
			dir := t.TempDir()
			t0, c0 := time.Now(), df220CPU()
			opt := mode.opt
			_, err := r.c.pullLayout(t.Context(), "app", rel, dir, &opt)
			mustOK(t, err)
			fmt.Printf("DF220LAB layout pull=%s release=%s wall_s=%.2f cpu_s=%.2f MB=%.1f entries=%d left_out=%d rebuilt=%d\n", mode.name, rel, time.Since(t0).Seconds(),
				(df220CPU() - c0).Seconds(), float64(df220Du(dir))/1e6, len(opt.named), len(opt.left), r.c.stats.Rebuilt)
			if mode.name == "all+referrers" && rel == "v3" {
				// the exact round trip: into another registry and out again, byte for byte
				r2 := df198New(t, func(c *ociConfig) { c.CacheBytes, c.Settle = 1<<30, true })
				t1 := time.Now()
				out, err := r2.c.pushLayout(t.Context(), dir, "copy", "")
				mustOK(t, err)
				r2.settle()
				fmt.Printf("DF220LAB layout push=%s wall_s=%.2f names=%d\n", mode.name, time.Since(t1).Seconds(), len(out))
				back := t.TempDir()
				o2 := ociPull{referrers: true}
				_, err = r2.c.pullLayout(t.Context(), "copy", rel, back, &o2)
				mustOK(t, err)
				a, _ := os.ReadFile(filepath.Join(dir, "index.json"))
				b, _ := os.ReadFile(filepath.Join(back, "index.json"))
				if !bytes.Equal(a, b) {
					t.Fatalf("index.json:\n%s\n%s", a, b)
				}
				filepath.WalkDir(filepath.Join(dir, "blobs"), func(p string, d fs.DirEntry, err error) error {
					if err == nil && d.Type().IsRegular() {
						x, _ := os.ReadFile(p)
						y, err := os.ReadFile(filepath.Join(back, "blobs/sha256", d.Name()))
						if err != nil || !bytes.Equal(x, y) {
							t.Fatalf("%s differs", d.Name())
						}
					}
					return nil
				})
				t2 := time.Now()
				res, err := r2.c.verify(t.Context(), 0)
				mustOK(t, err)
				fmt.Printf("DF220LAB verify copy wall_s=%.2f manifests=%d blobs=%d rebuilt=%d bad=%d\n", time.Since(t2).Seconds(), res.Manifests, res.Blobs, res.Rebuilt, len(res.Bad))
			}
		}
	}
	_ = subjects
}
