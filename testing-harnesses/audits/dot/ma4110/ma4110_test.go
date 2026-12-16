package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

var ma4110Mode int

func TestMA4110StructuredRangeRecipe(t *testing.T) {
	defer func() { ma4110Mode = 0 }()
	dir := os.Getenv("ZEROS3_MA4110_DIR")
	if dir == "" {
		t.Fatal("missing pinned fixture directory")
	}
	mf, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	mustOK(t, e)
	type row struct {
		F, File, Sha, Sha256 string
		Size                 int
	}
	var files []row
	mustOK(t, json.Unmarshal(mf, &files))
	if len(files) != 7 {
		t.Fatal("wrong source fixture count")
	}
	kinds := map[repKind]int{}
	for _, f := range files {
		t.Run(f.File, func(t *testing.T) {
			data, e := os.ReadFile(filepath.Join(dir, "data", f.File))
			mustOK(t, e)
			sum := sha256.Sum256(data)
			if len(data) != f.Size || hex.EncodeToString(sum[:]) != f.Sha256 {
				t.Fatal("wrong pin", f.F)
			}
			wanted := repKindSST
			if strings.HasSuffix(f.File, ".parquet") {
				wanted = repKindParquet
			}
			l := newAuthLab(t)
			l.put(f.File, data)
			l.s.rep.hardCodecs.Store(true)
			mem := map[[32]byte][]byte{}
			ma4110Mode = 0
			root, _, e := l.s.repConstructMem(l.man(f.File), bytes.NewReader(data), nil, 0, true, mem)
			l.s.rep.hardCodecs.Store(false)
			if e != nil || root == nil {
				t.Logf("MA4110 clean fallback file=%s err=%v", f.File, e)
				return
			}
			src := l.s.newRepSource(root.Descs, nil)
			defer src.close()
			src.mem = mem
			env := &repEnv{Src: src, Limits: repProdLimits}
			call, e := env.open(root.Rep)
			mustOK(t, e)
			if call.Rep.Kind != wanted {
				t.Logf("MA4110 clean fallback file=%s kind=%d expected=%d", f.File, call.Rep.Kind, wanted)
				return
			}
			kinds[wanted]++
			length := int64(len(data))
			q := [][2]int64{{0, 1}, {0, 0}, {length, 0}, {length - 32, 32}, {length - 512, 512},
				{17, min(4096, length-17)}, {length/2 - 17, min(4096, length/2)},
				{0, length}, {length / 3, length / 3}}
			// Repeat the otherwise-cheap edge ranges more often without letting
			// whole-file hard-codec replay dominate every allocation receipt.
			repeats := 4
			rounds := 5
			if testRace {
				repeats = 1
				rounds = 1
			}
			var stock [3]int64
			measure := func() [3]int64 {
				var calls [3]int64
				for i, r := range q {
					loops := 1
					if i < 7 {
						loops = repeats
					}
					for range loops {
						c, e := env.open(root.Rep)
						mustOK(t, e)
						rd, e := repRangeReader(c, r[0], r[1])
						mustOK(t, e)
						if rd == nil {
							t.Fatal("expected native range reader")
						}
						var out bytes.Buffer
						if e = rd(&out); e != nil || !bytes.Equal(out.Bytes(), data[r[0]:r[0]+r[1]]) {
							t.Fatalf("wire differs in mode %d at %v: %v", ma4110Mode, r, e)
						}
						if c.work != nil {
							calls[0] += c.work.steps.Load()
							calls[1] += c.work.bytes.Load()
							calls[2] += c.work.metadata.Load()
						}
					}
				}
				return calls
			}
			for round := range rounds {
				for a := range 4 {
					m := (round + a) % 4
					ma4110Mode = m
					var aa, bb runtime.MemStats
					runtime.ReadMemStats(&aa)
					now := time.Now()
					ch := measure()
					ns := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&bb)
					if round == 0 && a == 0 {
						stock = ch
					} else if ch != stock {
						t.Fatal("changed work charge", m, ch, stock)
					}
					t.Logf("MA4110 file=%s round=%d arm=%d ns=%d alloc=%d calls=%d", f.File, round, m, ns, bb.TotalAlloc-aa.TotalAlloc, bb.Mallocs-aa.Mallocs)
				}
			}
			for m := 0; m < 4; m++ {
				ma4110Mode = m
				n, outSum, e := env.reconstruct(root.Rep, io.Discard)
				mustOK(t, e)
				if n != length || outSum != sum {
					t.Fatal("whole proof differs", m)
				}
			}
			t.Logf("MA4110 exact: %s original range and whole bytes", f.File)
		})
	}
	if kinds[repKindParquet] < 2 || kinds[repKindSST] < 2 {
		t.Fatalf("insufficient native controls: %v", kinds)
	}
}
