//go:build df233lab

package main

// DF233 lab: what one repair of a damaged pack costs, staged (the pin) or in place (this engine), offline (`protect
// repair`) and online (the server's worker), on packs of Go's own source tree. The same file builds against the pin.
// go test -tags df233lab -run '^TestDF233Lab$' -v -timeout 2h .   DF233_LAB_WORK=dir (kept), DF233_LAB_ARM=name,
// DF233_LAB_OUT=file appends JSON lines, DF233_LAB_ROUNDS=n.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func df233LabIO(t *testing.T) map[string]int64 {
	b, err := os.ReadFile("/proc/self/io")
	mustOK(t, err)
	m := map[string]int64{}
	for _, l := range strings.Split(string(b), "\n") {
		if k, v, ok := strings.Cut(l, ": "); ok {
			m[k], _ = strconv.ParseInt(v, 10, 64)
		}
	}
	return m
}

func df233LabCPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// df233LabStore builds the pristine store once: every file of GOROOT/src an object, packed in 64 MiB packs, with local sets.
func df233LabStore(t *testing.T, work string) string {
	dir := filepath.Join(work, "pristine")
	if _, err := os.Stat(filepath.Join(dir, "PROTECT.json")); err == nil {
		return dir
	}
	os.RemoveAll(dir)
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("src"))
	root := filepath.Join(runtime.GOROOT(), "src")
	mustOK(t, filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		_, err = s.PutObject("src", rel, b, "application/octet-stream", nil)
		return err
	}))
	mustOK(t, s.Close())
	_, err = compactStore(dir, defaultCompactOptions())
	mustOK(t, err)
	mustOK(t, protectInit(dir, protInitOptions{M: -1}))
	s, err = OpenStore(dir)
	mustOK(t, err)
	_, err = s.protectSync(context.Background(), 0, nil, nil)
	mustOK(t, err)
	mustOK(t, s.Close())
	return dir
}

type df233LabRow struct {
	Arm, Mode, Damage string
	Round             int
	PackBytes         int64
	Exact             bool
	WallMs, CPUMs     float64
	ReadBytes         int64 `json:"rchar"`
	WriteBytes        int64 `json:"wchar"`
	DiskWrite         int64 `json:"write_bytes"`
	StagePeak         int64 `json:"staging_peak"`
	ReadCalls         int64 `json:"syscr"`
	WriteCalls        int64 `json:"syscw"`
	SameInode         bool
	// Reads of other objects while an online repair runs: count and latency quantiles, ms.
	Reads   int     `json:"reads_beside"`
	ReadP50 float64 `json:"read_p50_ms,omitempty"`
	ReadP99 float64 `json:"read_p99_ms,omitempty"`
	ReadMax float64 `json:"read_max_ms,omitempty"`
}

func TestDF233Lab(t *testing.T) {
	work := os.Getenv("DF233_LAB_WORK")
	if work == "" {
		t.Skip("DF233_LAB_WORK")
	}
	arm := os.Getenv("DF233_LAB_ARM")
	rounds, _ := strconv.Atoi(cmp.Or(os.Getenv("DF233_LAB_ROUNDS"), "3"))
	pristine := df233LabStore(t, work)
	var packs []string
	filepath.WalkDir(pristine, func(p string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, packFileSuffix) {
			packs = append(packs, p)
		}
		return nil
	})
	slices.SortFunc(packs, func(a, b string) int { return int(allocatedSize(b) - allocatedSize(a)) })
	big := packs[0] // a full 64 MiB pack
	var keys []string
	src := filepath.Join(runtime.GOROOT(), "src")
	filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			rel, _ := filepath.Rel(src, p)
			keys = append(keys, rel)
		}
		return nil
	})
	rel, _ := filepath.Rel(pristine, big)
	orig, err := os.ReadFile(big)
	mustOK(t, err)
	var out *os.File
	if p := os.Getenv("DF233_LAB_OUT"); p != "" {
		out, err = os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		mustOK(t, err)
		defer out.Close()
	}
	damages := map[string]func(b []byte, rng *rand.Rand){
		"one-4k": func(b []byte, rng *rand.Rand) { o := rng.IntN(len(b) - 4096); copy(b[o:], make([]byte, 4096)) },
		"eight-4k": func(b []byte, rng *rand.Rand) {
			for range 8 {
				o := rng.IntN(len(b) - 4096)
				copy(b[o:], make([]byte, 4096))
			}
		},
		"run-1m":    func(b []byte, rng *rand.Rand) { o := rng.IntN(len(b) - 1<<20); copy(b[o:], make([]byte, 1<<20)) },
		"footer-4k": func(b []byte, rng *rand.Rand) { copy(b[len(b)-4096:], make([]byte, 4096)) },
	}
	names := slices.Sorted(func(yield func(string) bool) {
		for k := range damages {
			if !yield(k) {
				return
			}
		}
	})
	for round := range rounds {
		for _, mode := range []string{"offline", "online", "online-reads"} {
			for _, dn := range names {
				if mode != "offline" && dn == "footer-4k" {
					continue // a pack whose index is damaged at the start is rebuilt by the start's own path (healer.absent)
				}
				dir := filepath.Join(work, "trial")
				os.RemoveAll(dir)
				mustOK(t, exec.Command("cp", "-a", pristine, dir).Run())
				pack := filepath.Join(dir, rel)
				b := bytes.Clone(orig)
				damages[dn](b, rand.New(rand.NewPCG(233, uint64(round))))
				mustOK(t, os.WriteFile(pack, b, 0o644))
				mustOK(t, exec.Command("sync").Run()) // what the copy and the damage wrote is not charged to the repair
				fi, _ := os.Stat(pack)
				ino := fi.Sys().(*syscall.Stat_t).Ino
				var peak atomic.Int64
				stop := make(chan struct{})
				var wg sync.WaitGroup
				wg.Go(func() {
					for {
						select {
						case <-stop:
							return
						case <-time.After(time.Millisecond):
						}
						var n int64
						filepath.WalkDir(filepath.Join(dir, "tmp"), func(p string, d fs.DirEntry, err error) error {
							if err == nil && !d.IsDir() {
								if i, err := d.Info(); err == nil {
									n += i.Size()
								}
							}
							return nil
						})
						if n > peak.Load() {
							peak.Store(n)
						}
					}
				})
				var s *Store
				var h *healer
				var lat []time.Duration
				rstop := make(chan struct{})
				var rwg sync.WaitGroup
				if mode != "offline" {
					s, h = df157Serve(t, dir)
				}
				if mode == "online-reads" { // its counters include the reader's: only its latencies are of interest
					rwg.Go(func() { // a reader beside the repair: what it waits for
						rng := rand.New(rand.NewPCG(1, 2))
						for {
							select {
							case <-rstop:
								return
							default:
							}
							k := keys[rng.IntN(len(keys))]
							t0 := time.Now()
							entry, sm, err := s.headServed("src", k)
							if err == nil && entry.size > 0 {
								rd := s.openServedReader(sm, byteRange{0, entry.size - 1})
								for {
									if _, err := rd.next(); err != nil {
										break
									}
								}
								rd.close()
							}
							lat = append(lat, time.Since(t0))
						}
					})
				}
				runtime.GC()
				io0, cpu0, t0 := df233LabIO(t), df233LabCPU(), time.Now()
				if mode == "offline" {
					var rep protRepairReport
					id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
					mustOK(t, protectRepairFiles(context.Background(), dir, map[string]bool{id: true}, true, &rep))
					if rep.RepairedPacks != 1 {
						t.Fatalf("%+v", rep)
					}
				} else {
					id := strings.TrimSuffix(filepath.Base(pack), packFileSuffix)
					h.add(healKey{tierHot, id}, "lab", false)
					if st := h.drain(t); st.PacksRepaired != 1 {
						t.Fatalf("%+v", st)
					}
				}
				wall, cpu, io1 := time.Since(t0), df233LabCPU()-cpu0, df233LabIO(t)
				close(stop)
				wg.Wait()
				close(rstop)
				rwg.Wait()
				if s != nil {
					mustOK(t, s.Close())
				}
				got, err := os.ReadFile(pack)
				mustOK(t, err)
				fi, _ = os.Stat(pack)
				row := df233LabRow{Arm: arm, Mode: mode, Damage: dn, Round: round, PackBytes: int64(len(orig)), Exact: bytes.Equal(got, orig),
					WallMs: float64(wall.Microseconds()) / 1000, CPUMs: float64(cpu.Microseconds()) / 1000,
					ReadBytes: io1["rchar"] - io0["rchar"], WriteBytes: io1["wchar"] - io0["wchar"], DiskWrite: io1["write_bytes"] - io0["write_bytes"],
					StagePeak: peak.Load(), SameInode: fi.Sys().(*syscall.Stat_t).Ino == ino,
					ReadCalls: io1["syscr"] - io0["syscr"], WriteCalls: io1["syscw"] - io0["syscw"], Reads: len(lat)}
				if len(lat) > 0 {
					slices.Sort(lat)
					q := func(f float64) float64 { return float64(lat[int(f*float64(len(lat)-1))].Microseconds()) / 1000 }
					row.ReadP50, row.ReadP99, row.ReadMax = q(0.5), q(0.99), q(1)
				}
				j, _ := json.Marshal(row)
				fmt.Println(string(j))
				if out != nil {
					out.Write(append(j, '\n'))
				}
				if !row.Exact {
					t.Fatalf("not exact: %s", j)
				}
			}
		}
	}
}
