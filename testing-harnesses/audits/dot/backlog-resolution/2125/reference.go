package main

import (
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"sort"
)

type piece struct {
	off, n int
	id     [32]byte
}
type row struct {
	name   string
	off, n int
}
type entry struct {
	id [32]byte
	n  int
}

func main() {
	body, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	h := sha256.Sum256(body)
	if hex.EncodeToString(h[:]) != "6473f086c61050950dfcc50c3e3133c24d16f571faa285dfdbd1b70db04728e3" {
		panic("source")
	}
	b, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var cat struct{ Refs map[string]json.RawMessage }
	if json.Unmarshal(b, &cat) != nil {
		panic("catalog")
	}
	var pieces []piece
	for off := 0; off < len(body); {
		n := findCDCBoundary(body[off:])
		pieces = append(pieces, piece{off, n, sha256.Sum256(body[off : off+n])})
		off += n
	}
	var rows []row
	var total int
	counts := map[int]int{}
	for k, v := range cat.Refs {
		var a []json.RawMessage
		if json.Unmarshal(v, &a) != nil {
			continue
		}
		if len(a) != 3 {
			panic("range")
		}
		var off, n int
		if json.Unmarshal(a[1], &off) != nil || json.Unmarshal(a[2], &n) != nil || off < 0 || n < 0 || off > len(body)-n {
			panic("range")
		}
		rows = append(rows, row{k, off, n})
		total += n
		for _, cap := range []int{512, 2048, 4096, 16384} {
			if n <= cap {
				counts[cap]++
			}
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].name < rows[j].name })
	fmt.Printf("actual source=%d CDC pieces=%d ranges=%d logical=%d <=512:%d <=2KiB:%d <=4KiB:%d <=16KiB:%d\n", len(body), len(pieces), len(rows), total, counts[512], counts[2048], counts[4096], counts[16384])
	for _, order := range []string{"canonical", "physical", "random1", "random2"} {
		q := append([]row(nil), rows...)
		switch order {
		case "physical":
			sort.Slice(q, func(i, j int) bool { return q[i].off < q[j].off })
		case "random1", "random2":
			seed := int64(1)
			if order == "random2" {
				seed = 2
			}
			rand.New(rand.NewSource(seed)).Shuffle(len(q), func(i, j int) { q[i], q[j] = q[j], q[i] })
		}
		for _, cap := range []int{0, 64 << 10, 128 << 10, 256 << 10, 1 << 20} {
			cache := list.New()
			m := map[[32]byte]*list.Element{}
			used, reads, fetch := 0, 0, 0
			for _, r := range q {
				for _, p := range pieces {
					if p.off >= r.off+r.n || p.off+p.n <= r.off {
						continue
					}
					if x := m[p.id]; x != nil {
						cache.MoveToBack(x)
						continue
					}
					reads++
					fetch += p.n
					if p.n <= cap {
						for used+p.n > cap {
							front := cache.Front()
							v := front.Value.(entry)
							used -= v.n
							delete(m, v.id)
							cache.Remove(front)
						}
						m[p.id] = cache.PushBack(entry{p.id, p.n})
						used += p.n
					}
				}
			}
			fmt.Printf("actual geometry order=%s capacity=%d chunk-misses=%d fetched-logical-piece-bytes=%d ratio=%.4f\n", order, cap, reads, fetch, float64(fetch)/float64(total))
		}
	}
}
