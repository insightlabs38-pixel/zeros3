package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

type case155 struct {
	name  string
	batch []compactCandidate
	data  map[[32]byte][]byte
	bad   [32]byte
	cap   int
}

func cases155(t *testing.T) []case155 {
	dir := os.Getenv("MA155_CORPUS")
	pick := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join(dir, name+".bin"))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	logs := [][]byte{pick("Apache"), pick("HDFS"), pick("Hadoop"), pick("OpenSSH"), pick("OpenStack"), pick("Linux")}
	mix := append(slices.Clone(logs), pick("gofmt"), pick("git-elf"), pick("held-sqlite"), pick("benchNRGBA-opaque.png-pixels"))
	rnd := rand.New(rand.NewSource(1556301))
	newcase := func(name string, homes [][]byte, n, size int) case155 {
		c := case155{name: name, data: make(map[[32]byte][]byte), cap: nativeDictMaxBytes}
		for j := 0; j < n; j++ {
			x := homes[j%len(homes)]
			if len(x) < size {
				t.Fatalf("short %s", name)
			}
			off := rnd.Intn(len(x) - size + 1)
			b := x[off : off+size]
			sum := sha256.Sum256(b)
			c.batch = append(c.batch, compactCandidate{sum: sum, size: int64(len(b))})
			c.data[sum] = b
		}
		return c
	}
	out := []case155{
		newcase("logs", logs, 24, 24<<10),
		newcase("legacy-nil", logs, 20, 4<<10),
		newcase("wide-mixed", mix, 38, 60<<10),
	}
	out[1].cap = packDictMaxBytes
	out[2].bad = out[2].batch[3].sum
	noise := make([]byte, 1<<20)
	rnd.Read(noise)
	out = append(out, newcase("no-probes", [][]byte{noise}, 12, 8<<10))
	return out
}

type variant155 struct {
	name       string
	selectDict func([]compactCandidate, func([32]byte) ([]byte, error), int, *[]int64) *packDict
}

func variantsList155() []variant155 {
	return []variant155{{"base", trialbase155}, {"scratch", trialscratch155}, {"nil", trialnil155}, {"construct", trialconstruct155}, {"score", trialscore155}, {"combined", trialcombined155}}
}

func TestMA155Trial(t *testing.T) {
	cs := cases155(t)
	vs := variantsList155()
	repeats := 3
	if os.Getenv("MA155_ONCE") != "" {
		repeats = 1
	}
	for z := 0; z < repeats; z++ {
		for ci, c := range cs {
			type receipt struct {
				d     *packDict
				costs []int64
				reads int
			}
			got := make([]receipt, len(vs))
			for slot := range vs {
				i := (slot + z + ci) % len(vs)
				if z%2 == 1 {
					i = len(vs) - 1 - i
				}
				v := vs[i]
				var costs []int64
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				reads := 0
				d := v.selectDict(c.batch, func(s [32]byte) ([]byte, error) {
					reads++
					if s == c.bad {
						return nil, errors.New("fixture unavailable")
					}
					return c.data[s], nil
				}, c.cap, &costs)
				ns := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				got[i] = receipt{d, costs, reads}
				ln, stream := 0, 0
				var sha [32]byte
				if d != nil {
					ln, stream, sha = len(d.data), len(d.stream), d.sha
				}
				fmt.Printf("MA155 %s %d %s %d %d %d %d %d %d %x %v\n", c.name, z, v.name, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, reads, ln, stream, sha, costs)
			}
			for i, v := range got {
				if !reflect.DeepEqual(v, got[0]) {
					t.Fatalf("%s, %s: score/winner/read mismatch %v %v, reads %d %d", c.name, vs[i].name, v.costs, got[0].costs, v.reads, got[0].reads)
				}
			}
		}
	}
}

func TestMA155Transitions(t *testing.T) {
	cs := cases155(t)
	a, b := cs[0].data[cs[0].batch[0].sum], cs[2].data[cs[2].batch[0].sum]
	inputs := [][]byte{a, b, bytes.Repeat([]byte("static sample abc"), 400), a[:2048]}
	var ctor *lzrcEncoder
	var prior []byte
	for i, data := range inputs {
		d := newNativeDictWith(data, nil, &ctor)
		want := newNativeDict(data, nil)
		if !reflect.DeepEqual(d, want) {
			t.Fatalf("ctor %d differs", i)
		}
		if i == 0 && d != nil {
			prior = slices.Clone(d.stream)
			defer func() {
				if !bytes.Equal(prior, d.stream) {
					t.Error("constructor stream aliased")
				}
			}()
		}
	}
	var re *lzrcEncoder = newLZRCEncoder()
	for i, name := range []string{"nil", "wide", "short", "nil", "wide", "nil", "short"} {
		var d *packDict
		if name != "nil" {
			if name == "wide" {
				d = newNativeDict(b, nil)
			} else {
				d = newNativeDict(a[:3072], nil)
			}
		}
		baseline := newLZRCEncoder()
		for _, e := range []*lzrcEncoder{re, baseline} {
			if d == nil {
				e.setDict(nil, nil)
			} else {
				e.setDict(d.data, d.model)
			}
		}
		for j, data := range inputs {
			limit := len(data) - 1
			if j == 1 {
				limit = 1
			} // scratch must also survive failed encodes
			w, wok := baseline.encodeBlock(nil, data, limit)
			v, vok := re.encodeBlock(re.rc.out[:0], data, limit)
			if wok != vok || !bytes.Equal(w, v) {
				t.Fatalf("transition %d %s input %d", i, name, j)
			}
		}
	}
	if len(strings.TrimSpace(os.Getenv("MA155_CORPUS"))) == 0 {
		t.Fatal("corpus missing")
	}
}
