//go:build linux

package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func df14Evict(t *testing.T, dir string) df0CachePages {
	t.Helper()
	p := df0DropPages(t, dir)
	if runtime.GOARCH != "amd64" {
		return p
	}
	for _, name := range []string{locatorGenerationName, locatorOrdinalName, "ordered.df14"} {
		f, err := os.Open(filepath.Join(dir, name))
		if os.IsNotExist(err) {
			continue
		}
		mustOK(t, err)
		info, err := f.Stat()
		mustOK(t, err)
		mustOK(t, f.Sync())
		data, err := syscall.Mmap(int(f.Fd()), 0, int(info.Size()), syscall.PROT_NONE, syscall.MAP_SHARED)
		mustOK(t, err)
		pages := make([]byte, (len(data)+os.Getpagesize()-1)/os.Getpagesize())
		read := func() int {
			_, _, err := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)), uintptr(unsafe.Pointer(&pages[0])))
			runtime.KeepAlive(data)
			runtime.KeepAlive(pages)
			if err != 0 {
				t.Fatal(err)
			}
			n := 0
			for _, v := range pages {
				n += int(v & 1)
			}
			return n
		}
		p.Pages += len(pages)
		p.WarmBefore += read()
		if _, _, err := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0); err != 0 {
			p.EvictionErrors++
		}
		p.WarmAfter += read()
		mustOK(t, syscall.Munmap(data))
		mustOK(t, f.Close())
	}
	return p
}

func df14LocatorResident(s *Store) int64 {
	var resident int64
	for _, ix := range s.packSnap().levels {
		resident += int64(cap(ix.recs)+cap(ix.dups))*int64(unsafe.Sizeof(locRec{})) + int64(cap(ix.tbl))*4
		if ix.disk != nil {
			resident += int64(len(ix.disk.tags)) * 8
			if ix.disk.ordinal != nil {
				resident += int64(len(ix.disk.ordinal.tags))*2 + int64(len(ix.disk.ordinal.ends))*4
			}
		}
	}
	return resident
}

func df14TimedOpen(t *testing.T, dir, family, profile string) *Store {
	t.Helper()
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	cpu, wall, startRead := fb13CPU(), time.Now(), satCounterFile("/proc/self/io")
	s := df14Open(t, dir, profile)
	opened := time.Since(wall)
	io := satDiff(startRead, satCounterFile("/proc/self/io"))
	cost := fb13CPU() - cpu
	runtime.GC()
	runtime.ReadMemStats(&after)
	df0Log(t, "DF14_OPEN", map[string]any{"family": family, "profile": profile, "elapsed_ns": opened.Nanoseconds(),
		"cpu_ns": cost.Nanoseconds(), "heap_delta": int64(after.HeapAlloc) - int64(before.HeapAlloc), "resident_arrays": df14LocatorResident(s),
		"rss_bytes": df10RSS(), "io": io})
	return s
}

func df14LookupPanel(t *testing.T, dir, family, profile string, n int, find func([32]byte) (packLoc, bool)) {
	t.Helper()
	for _, kind := range []string{"positive", "negative", "equal-tag-miss"} {
		q := make([][32]byte, 384)
		random := rand.New(rand.NewPCG(23, 11419))
		for i := range q {
			x := random.IntN(n)
			if kind == "negative" {
				x += n
			}
			q[i] = df14Digest(x)
			if kind == "equal-tag-miss" {
				q[i][31] ^= 1
			}
		}
		for _, temp := range []string{"advised-cold", "warm"} {
			var ev df0CachePages
			if temp == "advised-cold" {
				ev = df14Evict(t, dir)
			}
			want := kind == "positive"
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			io, cpu, wall := satCounterFile("/proc/self/io"), fb13CPU(), time.Now()
			times := make([]int64, 0, len(q))
			for _, id := range q {
				start := time.Now()
				_, ok := find(id)
				times = append(times, time.Since(start).Nanoseconds())
				if ok != want {
					t.Fatalf("%s %s wrong membership for %x", profile, kind, id)
				}
			}
			runtime.ReadMemStats(&b)
			elapsed := time.Since(wall)
			slices.Sort(times)
			df0Log(t, "DF14_LOOKUP", map[string]any{"family": family, "profile": profile, "kind": kind, "temperature": temp,
				"count": len(q), "p50_ns": times[len(times)/2], "p95_ns": times[len(times)*95/100], "elapsed_ns": elapsed.Nanoseconds(),
				"cpu_ns": (fb13CPU() - cpu).Nanoseconds(), "allocated_bytes": b.TotalAlloc - a.TotalAlloc, "io": satDiff(io, satCounterFile("/proc/self/io")),
				"eviction": ev})
		}
	}
}

func TestDF14Scale(t *testing.T) {
	if os.Getenv("ZEROS3_DF14_SCALE") == "" {
		t.Skip("set ZEROS3_DF14_SCALE to enable native metadata-scale panels")
	}
	for _, n := range []int{1024, 16384, 131072, 1048576} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := df14MetadataFixture(t, n, max(256, n/16), true)
			family := fmt.Sprint(n)
			df14BuildV2(t, dir, fb06Format(t, dir), family, "metadata")
			df14OrdinalBuildReceipt(t, dir, family, "metadata", locatorOrdinalRunRecords)
			active := 0
			for _, profile := range []string{"canonical", "generation", "tags", "ordinals", "ordered"} {
				t.Run(profile, func(t *testing.T) {
					s := df14TimedOpen(t, dir, family, map[bool]string{true: "canonical", false: profile}[profile == "ordered"])
					defer s.Close()
					if profile == "ordered" {
						path := filepath.Join(dir, "ordered.df14")
						start := time.Now()
						d := df14OrderedPut(t, path, s.packSnap())
						wire, alloc := df14FileAllocation(t, path)
						df0Log(t, "DF14_BUILD_ORDERED", map[string]any{"family": family, "wire_bytes": wire, "allocated": alloc,
							"build_ns": time.Since(start).Nanoseconds(), "resident_directory_bytes": len(d.pages) * int(unsafe.Sizeof(df14OrderedPage{})),
							"duplicate_reference_bound": len(s.packSnap().levels[0].dups) * 52})
						df14LookupPanel(t, dir, family, profile, n, func(id [32]byte) (packLoc, bool) {
							loc, ok, err := d.find(id)
							mustOK(t, err)
							if ok {
								want, found := s.packLookup(id)
								if !found || want != loc {
									t.Fatal("ordered lookup did not match native location")
								}
							}
							return loc, ok
						})
						return
					}
					if profile == "ordinals" {
						active++
					}
					df14LookupPanel(t, dir, family, profile, n, s.packLookup)
					if n == 1048576 {
						df14BatchPanel(t, family, profile, n, s.packSnap())
					}
				})
			}
			if active != 1 {
				t.Fatal("ordinal panel did not run")
			}
		})
	}
}

func df14BatchPanel(t *testing.T, family, profile string, population int, state *packState) {
	t.Helper()
	for _, workers := range []int{1, 4} {
		var group sync.WaitGroup
		start := make(chan struct{})
		const width, batches = 64, 32
		for i := range workers {
			group.Go(func() {
				var ids [width][32]byte
				var hits [width]*locRec
				for j := range ids {
					ids[j] = df14Digest((i*161993 + j*11827) % population)
					if j%2 != 0 {
						ids[j][31] ^= 1
					}
				}
				<-start
				for range batches {
					state.bestMany(ids[:], hits[:])
					for j, hit := range hits {
						if (hit != nil) != (j%2 == 0) || hit != nil && hit.sum != ids[j] {
							t.Errorf("batched result %d differs from its exact query", j)
							return
						}
					}
				}
			})
		}
		io, wall, cpu := satCounterFile("/proc/self/io"), time.Now(), fb13CPU()
		close(start)
		group.Wait()
		df0Log(t, "DF14_BATCH", map[string]any{"family": family, "profile": profile, "workers": workers,
			"requested": workers * width * batches, "elapsed_ns": time.Since(wall).Nanoseconds(),
			"cpu_ns": (fb13CPU() - cpu).Nanoseconds(), "io": satDiff(io, satCounterFile("/proc/self/io"))})
	}
}

func df14SignedPutHead(t *testing.T, s *Store, family, profile string, objects []df0Object) {
	t.Helper()
	server, signer := newTestServerAndSignerFor(t, s)
	h := httptest.NewServer(server)
	defer h.Close()
	last := objects[len(objects)-1]
	before := s.packSnap().distinct()
	cpu, wall, ioStart := fb13CPU(), time.Now(), satCounterFile("/proc/self/io")
	resp := doSignedRequest(t, h.Client(), h.URL, signer, "HEAD", "/b/"+last.key, nil, nil)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength != int64(len(last.raw)) {
		t.Fatalf("signed HEAD status=%d size=%d", resp.StatusCode, resp.ContentLength)
	}
	headNS := time.Since(wall).Nanoseconds()
	resp = doSignedRequest(t, h.Client(), h.URL, signer, "PUT", "/b/repeated-df14", last.raw, nil)
	_, err := io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	mustOK(t, err)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("signed repeat PUT status=%d", resp.StatusCode)
	}
	after := s.packSnap().distinct()
	df0Log(t, "DF14_PUT_HEAD", map[string]any{"family": family, "profile": profile, "input_bytes": len(last.raw), "head_ns": headNS,
		"total_ns": time.Since(wall).Nanoseconds(), "cpu_ns": (fb13CPU() - cpu).Nanoseconds(), "pack_records_before": before, "pack_records_after": after,
		"io": satDiff(ioStart, satCounterFile("/proc/self/io"))})
}

func df14NativePanel(t *testing.T, family, lane string, objects []df0Object, reverse bool) {
	t.Helper()
	base := df14Seed(t, family, lane, objects)
	df14Snapshot(t, base)
	base.close()
	profiles := []string{"canonical", "tags", "ordinals"}
	if reverse {
		slices.Reverse(profiles)
	}
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(base.dir)))
			switch profile {
			case "tags":
				df14BuildV2(t, dir, fb06Format(t, dir), family, lane)
			case "ordinals":
				df14OrdinalBuildReceipt(t, dir, family, lane, locatorOrdinalRunRecords)
			}
			total, packs, manifests := fb13Allocation(t, dir)
			df0Log(t, "DF14_NATIVE_ALLOC", map[string]any{"family": family, "mode": lane, "profile": profile,
				"allocated": total, "packs": packs, "manifests": manifests})
			l := &authLab{t: t, dir: dir, want: base.want}
			l.s = df14TimedOpen(t, dir, family+"/"+lane, profile)
			defer l.close()
			for _, class := range []string{"range4", "range64", "whole"} {
				ev := df14Evict(t, dir)
				n := 6
				if class == "whole" {
					n = 3
				}
				for _, temp := range []string{"advised-cold", "warm"} {
					num := n
					if temp == "advised-cold" {
						num = 1
					}
					m := df10Signed(t, l, objects, df10ClassTrace(objects, class, num, false), 1, true)
					m["family"], m["mode"], m["profile"], m["class"], m["temperature"] = family, lane, profile, class, temp
					if temp == "advised-cold" {
						m["eviction"] = ev
					}
					df0Log(t, "DF14_NATIVE_READ", m)
				}
			}
			df14SignedPutHead(t, l.s, family, profile, objects)
			l.verifyOK("DF14 read and dedup after opt-in reopen")
		})
	}
}

func TestDF14Confirmation(t *testing.T) {
	dir := os.Getenv("ZEROS3_DF14_CONFIRM")
	if dir == "" {
		t.Skip("set ZEROS3_DF14_CONFIRM to pinned extracted tar files")
	}
	t.Setenv("ZEROS3_WINDOW_CACHE_MIB", "0")
	t.Setenv("ZEROS3_ARCHIVE_BUCKET_REPLAY", "1")
	t.Setenv("ZEROS3_GZIP_SEQUENTIAL", "1")
	t.Setenv("ZEROS3_CONCAT_TREE_RANGES", "1")
	reverse := os.Getenv("ZEROS3_DF14_REVERSE") == "1"
	families := []string{"caniuse", "hello"}
	if reverse {
		slices.Reverse(families)
	}
	for _, f := range families {
		t.Run(f, func(t *testing.T) {
			versions := []string{"1.0.30001699", "1.0.30001706"}
			if f == "hello" {
				versions = []string{"2.12.1", "2.12.2"}
			}
			objects := df12Inputs(t, dir, []string{f + "-" + versions[0] + ".tar", f + "-" + versions[1] + ".tar"})
			lanes := []string{"cdc", "fine-small"}
			if reverse {
				slices.Reverse(lanes)
			}
			for _, lane := range lanes {
				t.Run(lane, func(t *testing.T) { df14NativePanel(t, f, lane, objects, reverse) })
			}
		})
	}
}

func TestDF14Alternatives(t *testing.T) {
	mdn := os.Getenv("ZEROS3_DF14_MDN")
	if mdn == "" {
		t.Skip("set DF14 MDN corpus path")
	}
	raw := df12Inputs(t, mdn, []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"})
	store := df14Seed(t, "mdn", "fine-small", raw)
	for j, p := range store.s.packSnap().packs {
		if !strings.HasSuffix(p.path, ".pack") {
			continue
		}
		df14PackPrototype(t, filepath.Join(t.TempDir(), fmt.Sprintf("experimental-%d.df14pack", j)), p)
	}
}

func TestDF14MDNOpportunity(t *testing.T) {
	root := os.Getenv("ZEROS3_DF14_MDN")
	if root == "" {
		t.Skip("set DF14 MDN corpus path")
	}
	objects := df12Inputs(t, root, []string{"mdn-5.5.0.json", "mdn-5.6.0.json", "mdn-5.7.0.json"})
	l := df14Seed(t, "mdn-opportunity", "fine-small", objects)
	l.close()
	base, packs, _ := fb13Allocation(t, l.dir)
	df14BuildV2(t, l.dir, fb06Format(t, l.dir), "mdn-opportunity", "fine-small")
	tagged, _, _ := fb13Allocation(t, l.dir)
	mustOK(t, os.Remove(filepath.Join(l.dir, locatorGenerationName)))
	df14OrdinalBuildReceipt(t, l.dir, "mdn-opportunity", "fine-small", locatorOrdinalRunRecords)
	ord, _, _ := fb13Allocation(t, l.dir)
	l.s = df14Open(t, l.dir, "ordinals")
	l.verifyOK("DF14 MDN original packs through ordinal locator")
	l.exact("DF14 native MDN allocation probe")
	df0Log(t, "DF14_MDN_OPPORTUNITY", map[string]any{"canonical": base, "tags": tagged, "ordinals": ord, "pack_allocation": packs})
}
