//go:build linux

package main

import (
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// df21Class names the part of the store a file belongs to.
func df21Class(root, path string) string {
	rel, _ := filepath.Rel(root, path)
	parts := strings.Split(rel, string(filepath.Separator))
	switch {
	case strings.HasSuffix(path, packFileSuffix):
		return "packs"
	case len(parts) > 1:
		return parts[0]
	}
	return "root"
}

type df21Alloc struct {
	Files int   `json:"files"`
	Size  int64 `json:"size"`
	Alloc int64 `json:"alloc"`
	Small int   `json:"files_under_4k"`
}

// df21Topology measures the store's physical topology: allocation by file
// class (st_size against st_blocks, so 4 KiB rounding is visible), the pack
// size distribution, where pack bytes go (payload, record and index framing,
// header and footer, dictionaries), and live against dead bytes from a
// reachability scan.
func df21Topology(t *testing.T, s *Store) map[string]any {
	t.Helper()
	classes := map[string]*df21Alloc{}
	mustOK(t, filepath.WalkDir(s.root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return nil // removed meanwhile
		}
		c := df21Class(s.root, path)
		a := classes[c]
		if a == nil {
			a = &df21Alloc{}
			classes[c] = a
		}
		a.Files++
		a.Size += info.Size()
		a.Alloc += info.Sys().(*syscall.Stat_t).Blocks * 512
		if info.Size() < 4096 {
			a.Small++
		}
		return nil
	}))
	st := s.packSnap()
	var sizes []int64
	var records, stored, logical, dictBytes, fixed, framing int64
	for i, p := range st.packs {
		if st.isGone(uint32(i)) || p.open {
			continue
		}
		sizes = append(sizes, p.size)
		records += int64(p.records)
		stored += p.stored
		logical += p.logical
		dictBytes += p.dictBytes
		fixed += packFixedBytes
		framing += int64(p.records) * packRecordBytes
	}
	slices.Sort(sizes)
	q := func(f float64) int64 {
		if len(sizes) == 0 {
			return 0
		}
		return sizes[min(len(sizes)-1, int(f*float64(len(sizes))))]
	}
	rr, err := s.reachabilityScan(false, nil)
	mustOK(t, err)
	us := s.packUsagesLive(rr.liveSet())
	var live, dead, reclaim int64
	util := make([]int, 5) // utilization quartiles, then fully live
	for _, u := range us {
		live += u.LiveBytes
		dead += u.DeadBytes
		reclaim += u.Reclaimable
		switch {
		case u.Utilization >= 0.999:
			util[4]++
		default:
			util[min(3, int(u.Utilization*4))]++
		}
	}
	return map[string]any{"classes": classes, "packs": len(sizes), "pack_size": map[string]int64{"p10": q(.1), "p50": q(.5), "p90": q(.9), "max": q(1)},
		"records": records, "payload_stored": stored, "payload_logical": logical, "dict_bytes": dictBytes, "pack_fixed": fixed,
		"record_framing": framing, "live_payload": live, "dead_bytes": dead, "reclaimable": reclaim,
		"utilization_quartiles_then_full": util, "locator": s.LocatorStats()}
}

// df21Extent is one physical read: a pack file, offset and length.
type df21Extent struct {
	File string `json:"f"`
	Off  int64  `json:"o"`
	N    int64  `json:"n"`
}

// df21Request is one logical read and the physical reads it made.
type df21Request struct {
	Key     string       `json:"key"`
	UUID    string       `json:"uuid"`
	SHA     string       `json:"sha"`
	Kind    string       `json:"kind"`
	Off     int64        `json:"off"`
	N       int64        `json:"n"`
	Extents []df21Extent `json:"extents"`
}

// df21TraceReads reads each retained version of keys whole and at random
// ranges (4 KiB, 64 KiB, 1 MiB) and returns every request with the physical
// reads (pread64 and read on files under the store) it made. The reads run
// serially in a child process (TestDF21ReadPanel) that opens the store
// shared, under strace with a seccomp filter, so only the traced calls stop
// it. A request starts at a marker stat of a path that cannot exist, so
// every read path counts, whatever cache or reader serves it.
func df21TraceReads(t *testing.T, s *Store, keys []string, seed uint64) []df21Request {
	t.Helper()
	r := rand.New(rand.NewPCG(seed, 21))
	var reqs []df21Request
	for _, key := range keys {
		vs, err := df20Versions(s, key)
		mustOK(t, err)
		for _, v := range vs {
			man, err := s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
			mustOK(t, err)
			add := func(kind string, off, n int64) {
				reqs = append(reqs, df21Request{Key: key, Kind: kind, Off: off, N: n, UUID: v.manifestUUID, SHA: hex.EncodeToString(v.manifestSHA256[:])})
			}
			add("whole", 0, man.TotalLength)
			for _, n := range []int64{4 << 10, 64 << 10, 1 << 20} {
				for range 4 {
					if man.TotalLength > n {
						add(map[int64]string{4 << 10: "range4k", 64 << 10: "range64k", 1 << 20: "range1m"}[n], r.Int64N(man.TotalLength-n), n)
					}
				}
			}
		}
	}
	work := t.TempDir()
	plan := filepath.Join(work, "plan.json")
	raw, err := json.Marshal(reqs)
	mustOK(t, err)
	mustOK(t, os.WriteFile(plan, raw, 0o644))
	marker := filepath.Join(work, "df21-request-")
	out := filepath.Join(work, "strace.txt")
	cmd := exec.Command("strace", "--seccomp-bpf", "-f", "-qq", "-y", "-e", "trace=pread64,read,newfstatat", "-o", out,
		os.Args[0], "-test.run", "^TestDF21ReadPanel$", "-test.count=1")
	cmd.Env = append(os.Environ(), "ZEROS3_DF21_PANEL_STORE="+s.root, "ZEROS3_DF21_PANEL_PLAN="+plan, "ZEROS3_DF21_PANEL_MARKER="+marker)
	if msg, err := cmd.CombinedOutput(); err != nil {
		if _, lookErr := exec.LookPath("strace"); lookErr != nil {
			t.Skipf("strace unavailable: %v", lookErr)
		}
		t.Fatalf("read panel: %v\n%s", err, msg)
	}
	raw, err = os.ReadFile(out)
	mustOK(t, err)
	// 1234 pread64(12</path/x.pack>, "..."..., 4096, 8192) = 4096
	re := regexp.MustCompile(`^\d+ +(pread64|read)\((\d+)<([^>]+)>, .*, (\d+)(?:, (\d+))?\) = (\d+)`)
	cur := -1
	for line := range strings.SplitSeq(string(raw), "\n") {
		if i := strings.Index(line, marker); i >= 0 {
			rest := line[i+len(marker):]
			if j := strings.IndexByte(rest, '"'); j >= 0 {
				rest = rest[:j]
			}
			if n, err := strconv.Atoi(rest); err == nil {
				cur = n
			} else {
				cur = -1
			}
			continue
		}
		m := re.FindStringSubmatch(line)
		if m == nil || cur < 0 || !strings.HasPrefix(m[3], s.root) {
			continue
		}
		got, _ := strconv.ParseInt(m[6], 10, 64)
		off := int64(-1) // read(2): sequential
		if m[1] == "pread64" {
			off, _ = strconv.ParseInt(m[5], 10, 64)
		}
		if got > 0 {
			rel, _ := filepath.Rel(s.root, m[3])
			reqs[cur].Extents = append(reqs[cur].Extents, df21Extent{rel, off, got})
		}
	}
	return reqs
}

// TestDF21ReadPanel is the child of df21TraceReads: it opens the store
// shared and performs the planned reads serially, each after its marker.
func TestDF21ReadPanel(t *testing.T) {
	root := os.Getenv("ZEROS3_DF21_PANEL_STORE")
	if root == "" {
		t.Skip("the child process of df21TraceReads")
	}
	var reqs []df21Request
	raw, err := os.ReadFile(os.Getenv("ZEROS3_DF21_PANEL_PLAN"))
	mustOK(t, err)
	mustOK(t, json.Unmarshal(raw, &reqs))
	s, err := openStoreWith(root, false, true, false)
	mustOK(t, err)
	defer s.Close()
	marker := os.Getenv("ZEROS3_DF21_PANEL_MARKER")
	for i, r := range reqs {
		sum, err := decodeHexSHA256(r.SHA)
		mustOK(t, err)
		man, err := s.readVerifiedManifest(r.UUID, sum)
		mustOK(t, err)
		os.Stat(marker + strconv.Itoa(i))
		got := repReadAll(t, s, man, byteRange{r.Off, r.Off + r.N - 1})
		if int64(len(got)) != r.N {
			t.Fatalf("%s: read %d bytes, want %d", r.Key, len(got), r.N)
		}
	}
	os.Stat(marker + "end")
}

// df21ReadSummary reduces traced requests per kind: logical requests,
// physical reads, bytes read per logical byte, and the reads left after
// coalescing extents of one file whose gap is at most 0, 64 KiB or 1 MiB
// (what a ranged remote GET or a multi-range request could merge).
func df21ReadSummary(reqs []df21Request) map[string]any {
	type acc struct {
		Requests, Reads, Files int
		Logical, Physical      int64
		Coalesced              map[string]int
	}
	by := map[string]*acc{}
	for _, r := range reqs {
		a := by[r.Kind]
		if a == nil {
			a = &acc{Coalesced: map[string]int{}}
			by[r.Kind] = a
		}
		a.Requests++
		a.Reads += len(r.Extents)
		a.Logical += r.N
		seen := map[string]bool{}
		for _, e := range r.Extents {
			a.Physical += e.N
			seen[e.File] = true
		}
		a.Files += len(seen)
		for _, gap := range []int64{0, 64 << 10, 1 << 20} {
			a.Coalesced[map[int64]string{0: "gap0", 64 << 10: "gap64k", 1 << 20: "gap1m"}[gap]] += len(df21Coalesce(r.Extents, gap))
		}
	}
	out := map[string]any{}
	for k, a := range by {
		out[k] = map[string]any{"requests": a.Requests, "reads_per_request": float64(a.Reads) / float64(a.Requests),
			"files_per_request": float64(a.Files) / float64(a.Requests), "read_amplification": float64(a.Physical) / float64(max(a.Logical, 1)),
			"coalesced_reads_per_request": map[string]float64{"gap0": float64(a.Coalesced["gap0"]) / float64(a.Requests),
				"gap64k": float64(a.Coalesced["gap64k"]) / float64(a.Requests), "gap1m": float64(a.Coalesced["gap1m"]) / float64(a.Requests)}}
	}
	return out
}

// df21Coalesce merges extents of one file whose gap is at most gap bytes.
func df21Coalesce(ext []df21Extent, gap int64) []df21Extent {
	sorted := slices.Clone(ext)
	slices.SortFunc(sorted, func(a, b df21Extent) int {
		if c := strings.Compare(a.File, b.File); c != 0 {
			return c
		}
		return int(a.Off - b.Off)
	})
	var out []df21Extent
	for _, e := range sorted {
		if n := len(out); n > 0 && out[n-1].File == e.File && e.Off <= out[n-1].Off+out[n-1].N+gap {
			out[n-1].N = max(out[n-1].N, e.Off+e.N-out[n-1].Off)
			continue
		}
		out = append(out, e)
	}
	return out
}

// df21WriteTrace appends the traced requests to ZEROS3_DF21_TRACE_OUT (JSONL)
// for the remote request-cost model, tagged with label.
func df21WriteTrace(t *testing.T, label string, reqs []df21Request) {
	t.Helper()
	path := os.Getenv("ZEROS3_DF21_TRACE_OUT")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	mustOK(t, err)
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, r := range reqs {
		mustOK(t, enc.Encode(map[string]any{"label": label, "req": r}))
	}
}

// df21Objects is the store's regular files by path (relative) with sizes:
// the object set a store mirrored file-for-file onto object storage holds.
func df21Objects(root string) map[string]int64 {
	out := map[string]int64{}
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				rel, _ := filepath.Rel(root, path)
				out[rel] = info.Size()
			}
		}
		return nil
	})
	return out
}

// df21ObjectOps is what a phase would cost against object storage if every
// file were an object: new or resized files are PUTs (multipart in 8 MiB
// parts above 8 MiB, one request per part plus initiate and complete),
// removed files DELETEs. Files that only grew in place (the journal, an
// open segment) count as one rewrite each.
type df21ObjectOps struct {
	Puts, PutRequests, Deletes int
	PutBytes                   int64
	Objects                    int
	ObjectBytes                int64
	Under128K                  int
	IABillableBytes            int64 // each object billed at least 128 KiB (infrequent-access classes)
}

func df21ObjectDiff(prev, next map[string]int64) df21ObjectOps {
	var ops df21ObjectOps
	for name, size := range next {
		ops.Objects++
		ops.ObjectBytes += size
		ops.IABillableBytes += max(size, 128<<10)
		if size < 128<<10 {
			ops.Under128K++
		}
		if old, ok := prev[name]; ok && old == size {
			continue
		}
		ops.Puts++
		ops.PutBytes += size
		if size > 8<<20 {
			ops.PutRequests += int((size+8<<20-1)/(8<<20)) + 2
		} else {
			ops.PutRequests++
		}
	}
	for name := range prev {
		if _, ok := next[name]; !ok {
			ops.Deletes++
		}
	}
	return ops
}

func TestDF21ConsolidateSmallPacks(t *testing.T) {
	u := func(idx int32, tr tier, size int64, live int) packUsage {
		return packUsage{idx: idx, tier: tr, Size: size, LiveRecords: live, Records: max(live, 1)}
	}
	us := []packUsage{u(0, tierHot, 100, 1), u(1, tierHot, 200, 1), u(2, tierHot, 5000, 1), u(3, tierHot, 300, 1),
		u(4, tierHot, 50, 0), u(5, tierWarm, 10, 1), u(6, tierHot, 400, 1)}
	var res RepackResult
	sel := consolidateSmallPacks(us, []packUsage{us[1]}, 1000, 4, &res)
	var got []int32
	for _, x := range sel {
		got = append(got, x.idx)
	}
	// hot holds four live small packs (0, 1, 3, 6; 1 already selected); the
	// dead pack 4 and the lone warm pack 5 stay out.
	if !slices.Equal(got, []int32{1, 0, 3, 6}) || res.ConsolidatedPacks != 3 || res.ConsolidatedBytes != 800 {
		t.Fatalf("selection %v, %+v", got, res)
	}
	res = RepackResult{}
	if sel := consolidateSmallPacks(us[:3], nil, 1000, 4, &res); len(sel) != 0 {
		t.Fatalf("three small packs were consolidated: %v", sel)
	}
}
