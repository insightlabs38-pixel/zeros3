package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/rand"
	"runtime"
	"testing"
)

type input153 struct {
	name string
	key  [32]byte
	t    tier
}
type reps153 struct {
	name string
	hx   map[string]chunkWant
	bin  map[[32]byte]chunkWant
	tbl  *digestTable
}

var kinds153 = []string{"hex", "hex-pairs", "binary", "freeze", "slots"}

var pairs153 = func() (t [256]uint16) {
	const a = "0123456789abcdef"
	for i := range t {
		t[i] = uint16(a[i>>4]) | uint16(a[i&15])<<8
	}
	return
}()

func toPair153(k *[32]byte, dst *[64]byte) {
	for i, b := range k {
		binary.LittleEndian.PutUint16(dst[i*2:], pairs153[b])
	}
}

func fold153(w chunkWant, ok bool, t tier) chunkWant {
	if !ok {
		w.t = t
	}
	w.t = min(w.t, t)
	w.mask |= 1 << t
	return w
}
func build153(v string, rows []input153, hint int) *reps153 {
	d := &reps153{name: v}
	if v == "binary" {
		d.bin = make(map[[32]byte]chunkWant, hint)
		for _, r := range rows {
			k, e := decodeHexSHA256(r.name)
			if e != nil {
				panic(e)
			}
			w, ok := d.bin[k]
			d.bin[k] = fold153(w, ok, r.t)
		}
		return d
	}
	m := make(map[string]chunkWant, hint)
	for _, r := range rows {
		w, ok := m[r.name]
		m[r.name] = fold153(w, ok, r.t)
	}
	switch v {
	case "hex", "hex-pairs":
		d.hx = m
	case "freeze":
		d.bin = make(map[[32]byte]chunkWant, len(m))
		for name, w := range m {
			k, e := decodeHexSHA256(name)
			if e != nil {
				panic(e)
			}
			d.bin[k] = w
		}
	case "slots":
		d.tbl = newDigestTable(len(m))
		for name, w := range m {
			k, e := decodeHexSHA256(name)
			if e != nil {
				panic(e)
			}
			d.tbl.put(k, int64(w.t)<<8|int64(w.mask))
		}
	default:
		panic(v)
	}
	return d
}
func (d *reps153) get(k [32]byte) (chunkWant, bool) {
	switch d.name {
	case "hex", "hex-pairs":
		var h [64]byte
		if d.name == "hex" {
			hex.Encode(h[:], k[:])
		} else {
			toPair153(&k, &h)
		}
		w, ok := d.hx[string(h[:])]
		return w, ok
	case "slots":
		i := d.tbl.find(k)
		if i < 0 {
			return chunkWant{}, false
		}
		w := d.tbl.lens[i]
		return chunkWant{tier(w >> 8), uint8(w)}, true
	default:
		w, ok := d.bin[k]
		return w, ok
	}
}
func make153(n, repeat int) ([]input153, [][32]byte) {
	rows := make([]input153, 0, n*repeat)
	keys := make([][32]byte, n)
	ss := make([]string, n)
	for i := range n {
		var in [16]byte
		binary.LittleEndian.PutUint64(in[:8], uint64(i))
		binary.LittleEndian.PutUint64(in[8:], uint64(n)*682931)
		keys[i] = sha256.Sum256(in[:])
		ss[i] = hex.EncodeToString(keys[i][:])
	}
	for j := range repeat {
		for i, k := range keys {
			rows = append(rows, input153{ss[i], k, tier((i + j) % 3)})
		}
	}
	rand.New(rand.NewSource(19333)).Shuffle(len(rows), func(i, j int) { rows[i], rows[j] = rows[j], rows[i] })
	return rows, keys
}
func prove153(t *testing.T, rows []input153, keys [][32]byte, hint int) {
	base := build153("hex", rows, hint)
	for _, v := range kinds153 {
		d := build153(v, rows, hint)
		for _, k := range keys {
			a, ok := base.get(k)
			b, ok2 := d.get(k)
			if a != b || ok != ok2 {
				t.Fatal("tier/mask disagreement", v, a, b, ok, ok2)
			}
			miss := sha256.Sum256(k[:])
			a, ok = base.get(miss)
			b, ok2 = d.get(miss)
			if a != b || ok != ok2 {
				t.Fatal("miss disagreement", v)
			}
		}
	}
}
func TestMA153TierKeyParity(t *testing.T) {
	for _, n := range []int{1, 17, 1024, 16384} {
		r, k := make153(n, 6)
		prove153(t, r, k, n)
	}
}
func TestMA153NativeObservations(t *testing.T) {
	path, _ := df22Store(t, 28, 260000)
	s, e := OpenStore(path)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var rows []input153
	seen := make(map[[32]byte]struct{})
	pol := tierPolicy{}.resolver()
	old := &tierTargets{want: map[string]chunkWant{}}
	baseObs := old.observer(pol)
	rr, e := s.computeReachabilityObserved(false, func(sc rootScope, bucket, key string, ch []chunkRef) {
		baseObs(sc, bucket, key, ch)
		where := pol.resolve(sc, bucket, key)
		for _, r := range ch {
			k, e := decodeHexSHA256(r.SHA256)
			if e != nil || hex.EncodeToString(k[:]) != r.SHA256 {
				t.Fatal("native unexpected ref", r.SHA256, e)
			}
			seen[k] = struct{}{}
			rows = append(rows, input153{r.SHA256, k, where})
		}
	})
	if e != nil || !rr.OK() || len(rows) == 0 {
		t.Fatal("native root observation failed", e, len(rows))
	}
	var keys [][32]byte
	for k := range seen {
		keys = append(keys, k)
	}
	prove153(t, rows, keys, len(keys))
	for _, v := range kinds153 {
		d := build153(v, rows, len(keys))
		for _, k := range keys {
			a, ok := old.of(k)
			b, ok2 := d.get(k)
			if a != b || ok != ok2 {
				t.Fatal("observer parity", v)
			}
		}
	}
	fmt.Printf("NATIVE153\t%d\t%d\t%d\t%d\n", len(rows), len(keys), rr.CurrentRootCount, rr.HistoricalRootCount)
}

var sink153 *reps153
var wantSink153 chunkWant

func BenchmarkMA153(b *testing.B) {
	for _, n := range []int{1024, 16384, 65536} {
		for _, repeats := range []int{1, 8} {
			rows, keys := make153(n, repeats)
			for _, v := range kinds153 {
				p := fmt.Sprintf("%d/%d/%s", n, repeats, v)
				b.Run(p+"/build", func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						sink153 = build153(v, rows, n)
					}
					sink153 = nil
				})
				if repeats != 1 {
					continue
				}
				d := build153(v, rows, n)
				for _, mode := range []string{"hit", "zipf", "miss"} {
					r := rand.New(rand.NewSource(40327))
					z := rand.NewZipf(r, 1.08, 1, uint64(n-1))
					q := make([][32]byte, 8192)
					for i := range q {
						if mode == "zipf" {
							q[i] = keys[z.Uint64()]
						} else {
							q[i] = keys[r.Intn(n)]
						}
						if mode == "miss" {
							q[i] = sha256.Sum256(q[i][:])
						}
					}
					b.Run(p+"/"+mode, func(b *testing.B) {
						b.ReportAllocs()
						var j int
						for b.Loop() {
							wantSink153, _ = d.get(q[j&8191])
							j++
						}
					})
				}
			}
		}
	}
}
func TestMA153Retained(t *testing.T) {
	for _, n := range []int{1024, 16384, 65536} {
		rows, _ := make153(n, 1)
		for rep := range 5 {
			for j := range kinds153 {
				v := kinds153[(j+rep)%len(kinds153)]
				var a, b runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&a)
				d := build153(v, rows, n)
				runtime.GC()
				runtime.ReadMemStats(&b)
				fmt.Printf("LIVE153\t%d\t%d\t%s\t%d\n", n, rep, v, int64(b.HeapAlloc)-int64(a.HeapAlloc))
				runtime.KeepAlive(d)
			}
		}
		runtime.KeepAlive(rows)
	}
}
