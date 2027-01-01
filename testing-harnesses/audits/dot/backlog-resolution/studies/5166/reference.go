package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"container/list"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"sort"
)

type event struct {
	ID, Key, Filename string
	T, V              uint64
}
type span struct{ lo, n, state int }

func data(v event) []byte {
	id, e := hex.DecodeString(v.ID)
	if e != nil || len(id) != 32 {
		panic("event id")
	}
	b := append([]byte(nil), id...)
	b = binary.LittleEndian.AppendUint64(b, v.T)
	b = binary.LittleEndian.AppendUint64(b, v.V)
	b = binary.AppendUvarint(b, uint64(len(v.Filename)))
	return append(b, v.Filename...)
}
func frame(s span, values [][]byte) []byte {
	b := binary.AppendUvarint([]byte{byte(s.state)}, uint64(s.n))
	for i := s.lo; i < s.lo+s.n; i++ {
		b = append(b, values[i]...)
	}
	return b
}

type entry struct{ i, n int }
type outcome struct {
	Stride, Window, Capacity, Parents, Logical, Fetches, Hits, Intervals, PeakUnion, PeakWindow, PeakCache int
	FetchedBytes                                                                                           int64
	Digest                                                                                                 string
}

func scan(stride, window, cap int, spans []span, values [][]byte, want [32]byte) outcome {
	l := list.New()
	cache := map[int]*list.Element{}
	cached := 0
	res := outcome{Stride: stride, Window: window, Capacity: cap, Parents: len(spans)}
	h := sha256.New()
	for lo := 0; lo < len(spans); lo += window {
		end := min(lo+window, len(spans))
		set := map[int]bool{}
		for _, r := range spans[lo:end] {
			res.Logical += r.n
			for i := r.lo; i < r.lo+r.n; i++ {
				set[i] = true
			}
		}
		keys := make([]int, 0, len(set))
		for i := range set {
			keys = append(keys, i)
		}
		sort.Ints(keys)
		working := map[int][]byte{}
		var workBytes, overlap int
		lastMiss := -2
		for _, i := range keys {
			b := values[i]
			n := len(b)
			working[i] = b
			workBytes += n
			if at := cache[i]; at != nil {
				l.MoveToFront(at)
				res.Hits++
				overlap += n
			} else {
				res.Fetches++
				res.FetchedBytes += int64(n)
				if i != lastMiss+1 {
					res.Intervals++
				}
				lastMiss = i
				if n <= cap {
					for cached+n > cap {
						back := l.Back()
						if back == nil {
							panic("cache accounting")
						}
						v := back.Value.(entry)
						if working[v.i] != nil {
							overlap -= v.n
						}
						cached -= v.n
						delete(cache, v.i)
						l.Remove(back)
					}
					cache[i] = l.PushFront(entry{i, n})
					cached += n
					overlap += n
				}
			}
			if overlap < 0 || overlap > workBytes || overlap > cached || cached > cap {
				panic("working union accounting")
			}
			res.PeakUnion = max(res.PeakUnion, workBytes+cached-overlap)
			res.PeakWindow = max(res.PeakWindow, workBytes)
			res.PeakCache = max(res.PeakCache, cached)
		}
		for _, s := range spans[lo:end] {
			b := binary.AppendUvarint([]byte{byte(s.state)}, uint64(s.n))
			for i := s.lo; i < s.lo+s.n; i++ {
				v := working[i]
				if v == nil {
					panic("missing exact selected child")
				}
				b = append(b, v...)
			}
			if !bytes.Equal(b, frame(s, values)) {
				panic("output")
			}
			h.Write(b)
		}
	}
	var got [32]byte
	copy(got[:], h.Sum(nil))
	if got != want {
		panic("exact whole digest")
	}
	res.Digest = hex.EncodeToString(got[:])
	return res
}
func main() {
	f, e := os.Open(os.Args[1])
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var ev []event
	for sc.Scan() {
		var v event
		if e = json.Unmarshal(sc.Bytes(), &v); e != nil {
			panic(e)
		}
		ev = append(ev, v)
	}
	if e = sc.Err(); e != nil || len(ev) != 21559 {
		panic(fmt.Sprint(e, len(ev)))
	}
	sort.Slice(ev, func(i, j int) bool {
		a, b := ev[i], ev[j]
		if a.Key != b.Key {
			return a.Key < b.Key
		}
		if a.T != b.T {
			return a.T < b.T
		}
		return a.ID < b.ID
	})
	var groups [][2]int
	values := make([][]byte, len(ev))
	for i, v := range ev {
		values[i] = data(v)
	}
	for i := 0; i < len(ev); {
		j := i + 1
		for j < len(ev) && ev[j].Key == ev[i].Key {
			j++
		}
		groups = append(groups, [2]int{i, j})
		i = j
	}
	if len(groups) != 16 {
		panic("groups")
	}
	for _, stride := range []int{64, 16, 8} {
		var ss []span
		for _, g := range groups {
			for i := g[0]; i < g[1]; i += stride {
				ss = append(ss, span{i, min(64, g[1]-i), 0})
			}
		}
		ss = append(ss, span{0, 0, 1}, span{0, 0, 2}, span{len(ev), 0, 0})
		if stride == 8 {
			rand.New(rand.NewSource(5148+64+8)).Shuffle(len(ss), func(i, j int) { ss[i], ss[j] = ss[j], ss[i] })
		}
		h := sha256.New()
		for _, s := range ss {
			h.Write(frame(s, values))
		}
		var want [32]byte
		copy(want[:], h.Sum(nil))
		for _, window := range []int{16, 64, 256, 1024, len(ss)} {
			for _, cap := range []int{0, 64 << 10, 256 << 10, 1 << 20, 4 << 20} {
				r := scan(stride, window, cap, ss, values, want)
				b, e := json.Marshal(r)
				if e != nil {
					panic(e)
				}
				fmt.Println(string(b))
			}
		}
	}
}
