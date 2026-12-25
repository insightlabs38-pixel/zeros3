package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"math"
	"slices"
	"sync"
)

func (s *Store) runWhole957(tbl *digestTable, ms []wholeMember, p *wholePlan, workers int, aliases []int, report func(j int, kind, detail string)) {
	type state struct {
		hs       hash.Hash
		streamed int64
		i        int32
		failed   bool
		sum      [32]byte
		done     bool
	}
	states := make([]state, len(ms))
	feed := func(j int, data []byte, err error) {
		st := &states[j]
		m := &ms[j]
		i := st.i
		st.i++
		if st.failed {
			return
		}
		if err != nil {
			st.failed, st.hs = true, nil
			report(j, "corrupt", "chunk "+hex.EncodeToString(tbl.keys[m.refs[i]][:])+" could not be re-read for whole-object verification: "+err.Error())
			return
		}
		rep := aliases[j]
		if rep == j {
			if st.hs == nil {
				st.hs = sha256.New()
			}
			st.hs.Write(data)
		}
		st.streamed += int64(len(data))
		if int(st.i) < len(m.refs) {
			return
		}
		if rep == j {
			st.sum = [32]byte(st.hs.Sum(nil))
			st.done = true
		} else {
			prior := &states[rep]
			if !prior.done || prior.failed {
				panic("invalid alias certificate")
			}
			st.sum = prior.sum
			st.done = true
		}
		switch {
		case st.streamed != m.total:
			report(j, "corrupt", fmt.Sprintf("streamed %d chunk bytes, want total_length %d", st.streamed, m.total))
		case st.sum != m.want:
			report(j, "corrupt", "whole-object sha256 does not match manifest object_sha256")
		}
		st.hs = nil
	}
	data := make([][]byte, len(p.reads))
	errs := make([]error, len(p.reads))
	left := slices.Clone(p.uses)
	pre := s.newWholePrefetch()
	// hooks[r] counts the members whose earliest read is r: their
	// hookVerifyWholeObj fires just before read r is issued (tests only).
	var hooks []int32
	if testHook != nil {
		first := make([]int32, len(ms))
		for j := range first {
			first[j] = math.MaxInt32
		}
		for q, j := range p.seqM {
			first[j] = min(first[j], p.seqR[q])
		}
		hooks = make([]int32, len(p.reads))
		for _, r := range first {
			hooks[r]++
		}
	}
	fire := func(r int) {
		if hooks != nil {
			for range hooks[r] {
				fireTestHook(hookVerifyWholeObj)
			}
		}
	}
	if workers <= 1 {
		h := &packHandles{}
		defer h.close()
		next := int32(0)
		for q, j := range p.seqM {
			r := p.seqR[q]
			if r == next {
				pre.at(tbl, p, int(r))
				fire(int(r))
				data[r], errs[r] = s.casReadH(tbl.keys[p.reads[r]], nil, h)
				next++
			}
			feed(int(j), data[r], errs[r])
			if left[r]--; left[r] == 0 {
				data[r] = nil
			}
		}
		return
	}
	// readers: claim reads in order, at most window ahead of the first use
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	ready := make([]bool, len(p.reads))
	var claimed, consumed int
	stop := false
	window := 2 * workers
	var wg sync.WaitGroup
	for w := 0; w < min(workers, len(p.reads)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h := &packHandles{}
			defer h.close()
			for {
				mu.Lock()
				for !stop && claimed < len(p.reads) && claimed >= consumed+window {
					cond.Wait()
				}
				if stop || claimed >= len(p.reads) {
					mu.Unlock()
					return
				}
				r := claimed
				claimed++
				fire(r) // under mu: a later read is not issued before this read's hooks ran
				mu.Unlock()
				d, err := s.casReadH(tbl.keys[p.reads[r]], nil, h)
				mu.Lock()
				data[r], errs[r], ready[r] = d, err, true
				cond.Broadcast()
				mu.Unlock()
			}
		}()
	}
	// hashers: member j belongs to hasher j % workers
	type job struct {
		j    int32
		data []byte
		err  error
	}
	chans := make([]chan job, workers)
	var hw sync.WaitGroup
	for w := range chans {
		chans[w] = make(chan job, 4)
		hw.Add(1)
		go func(c chan job) {
			defer hw.Done()
			for jb := range c {
				feed(int(jb.j), jb.data, jb.err)
			}
		}(chans[w])
	}
	next := int32(0)
	for q, j := range p.seqM {
		r := p.seqR[q]
		if r == next {
			pre.at(tbl, p, int(r))
			mu.Lock()
			for !ready[r] {
				cond.Wait()
			}
			consumed = int(r) + 1
			cond.Broadcast()
			mu.Unlock()
			next++
		}
		chans[aliases[int(j)]%workers] <- job{int32(j), data[r], errs[r]}
		if left[r]--; left[r] == 0 {
			data[r] = nil
		}
	}
	for _, c := range chans {
		close(c)
	}
	hw.Wait()
	mu.Lock()
	stop = true
	cond.Broadcast()
	mu.Unlock()
	wg.Wait()
}
