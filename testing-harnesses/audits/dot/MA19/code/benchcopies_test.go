package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type tierResolverMA19 struct {
	rules   [numScopes][]resolvedRule
	indexed *tierResolverIndex // nil for small policies
}
type tierResolverIndex struct {
	defaultTier [numScopes]tier
	scopes      [numScopes]map[string][]resolvedRule
}

func (p tierPolicy) resolverMA19() tierResolverMA19 {
	var rs tierResolverMA19
	for _, r := range p.rules {
		sc, _ := parseScope(r.Scope)
		t, _ := parseTier(r.Tier)
		rank := [2]int{0, 0} // scope-wide
		if r.Bucket != "" {
			rank = [2]int{1, 0} // bucket-wide
			if r.Prefix != "" {
				rank = [2]int{1, 1 + len(r.Prefix)}
			}
		}
		rs.rules[sc] = append(rs.rules[sc], resolvedRule{r.Bucket, r.Prefix, rank, t})
	}
	for sc := range numScopes {
		scope := rs.rules[sc]
		if len(scope) <= 8 {
			continue
		}
		if rs.indexed == nil {
			rs.indexed = &tierResolverIndex{defaultTier: builtinScopeTiers}
		}
		by := make(map[string][]resolvedRule, min(len(scope), 64))
		explicitDefault := false
		for lo := 0; lo < len(scope); {
			bucket := scope[lo].bucket
			hi := lo + 1
			for hi < len(scope) && scope[hi].bucket == bucket {
				hi++
			}
			if bucket == "" {
				if !explicitDefault {
					rs.indexed.defaultTier[sc] = scope[lo].t
					explicitDefault = true
				}
			} else if earlier, ok := by[bucket]; ok {
				// Non-canonical private callers may present several runs for a bucket.
				by[bucket] = append(earlier, scope[lo:hi]...)
			} else {
				by[bucket] = scope[lo:hi:hi]
			}
			lo = hi
		}
		byLength := func(a, b resolvedRule) int { return cmp.Compare(len(b.prefix), len(a.prefix)) }
		for _, rules := range by {
			if !slices.IsSortedFunc(rules, byLength) {
				slices.SortStableFunc(rules, byLength)
			}
		}
		rs.indexed.scopes[sc] = by
		rs.rules[sc] = nil
	}
	return rs
}

// resolve applies the most specific matching rule of the root's scope. Two
// matching rules cannot share a rank (that would be one selector), so the
// choice is deterministic.
func (rs tierResolverMA19) resolve(scope rootScope, bucket, key string) tier {
	if rs.indexed != nil && rs.indexed.scopes[scope] != nil {
		for _, r := range rs.indexed.scopes[scope][bucket] {
			if strings.HasPrefix(key, r.prefix) {
				return r.t
			}
		}
		return rs.indexed.defaultTier[scope]
	}
	best, bestRank := builtinScopeTiers[scope], [2]int{-1, -1}
	for _, r := range rs.rules[scope] {
		if (r.bucket == "" || r.bucket == bucket && strings.HasPrefix(key, r.prefix)) && (r.rank[0] > bestRank[0] || r.rank[0] == bestRank[0] && r.rank[1] > bestRank[1]) {
			best, bestRank = r.t, r.rank
		}
	}
	return best
}

func (s *Store) classifyPackMA19(st *packState, idx int32, tg *tierTargets, loose map[[32]byte]int64) (packClass, error) {
	p := st.packs[idx]
	info, entries, err := loadPackFile(p.path)
	if err != nil || info.id != p.id {
		return packClass{}, fmt.Errorf("pack %s changed or is unreadable (%v)", p.label(), err)
	}
	c := packClass{records: len(entries)}
	var locs [4]packLoc
	for _, e := range entries {
		w, live := tg.of(e.sha)
		if !live {
			c.dead++
			c.deadStored += int64(e.stored)
			continue
		}
		other, firstTarget := false, false
		haveTarget := false
		for _, loc := range st.appendLocs(locs[:0], e.sha) {
			if loc.tier != w.t {
				continue
			}
			if !haveTarget {
				firstTarget = loc.pack == idx
				haveTarget = true
			}
			if loc.pack != idx {
				other = true
			}
		}
		_, isLoose := loose[e.sha]
		switch {
		case w.t == p.tier && firstTarget:
			c.keep++
			c.keepStored += int64(e.stored)
			c.keepLogical += int64(e.logical)
		case other || w.t == tierHot && isLoose:
			c.redundant++
		default:
			c.moved++
			c.movedMask |= 1 << w.t
			c.movedStored += int64(e.stored)
			c.movedLogical += int64(e.logical)
		}
	}
	return c, nil
}

func (s *Store) summarizeTargetsMA19(rr reachabilityResult, tg *tierTargets, res *RebalanceResult) {
	res.RootCounts = map[string]int{"current": rr.CurrentRootCount, "history": rr.HistoricalRootCount, "snapshot": rr.SnapshotRootCount, "multipart": rr.MultipartRootCount}
	res.ChunksByTarget, res.LogicalBytesByTarget, res.ChunksRequested = map[string]int64{}, map[string]int64{}, map[string]int64{}
	var chunks, logical, requests [numTiers]int64
	for sha, w := range tg.want {
		chunks[w.t]++
		logical[w.t] += rr.ChunkLength[sha]
		for t := range numTiers {
			if w.mask&(1<<t) != 0 {
				requests[t]++
			}
		}
		if w.mask>>(w.t+1) != 0 {
			res.ChunksPromotedBySharing++
		}
	}
	for t := range numTiers {
		name := t.String()
		res.ChunksByTarget[name], res.LogicalBytesByTarget[name], res.ChunksRequested[name] = chunks[t], logical[t], requests[t]
	}
}

func checkContentRangeMA19(h string, off, n, size int64) error {
	// Canonical successful response needs neither scanning nor formatting
	// interfaces. Everything else follows the existing diagnostic path.
	var buf [80]byte
	want := append(buf[:0], "bytes "...)
	want = strconv.AppendInt(want, off, 10)
	want = append(want, '-')
	want = strconv.AppendInt(want, off+n-1, 10)
	want = append(want, '/')
	want = strconv.AppendInt(want, size, 10)
	if h == string(want) {
		return nil
	}
	var a, b, total int64
	if _, err := fmt.Sscanf(h, "bytes %d-%d/%d", &a, &b, &total); err != nil || h != fmt.Sprintf("bytes %d-%d/%d", a, b, total) {
		return fmt.Errorf("malformed Content-Range %q", h)
	}
	if a != off || b != off+n-1 || total != size {
		return fmt.Errorf("Content-Range %q does not answer bytes %d-%d of a %d-byte object", h, off, off+n-1, size)
	}
	return nil
}

func (r *remoteStore) getIntoMA19(ctx context.Context, key string, size, off int64, dst [][]byte, filled func(i int)) error {
	var n int64
	for _, d := range dst {
		n += int64(len(d))
	}
	if off < 0 || n <= 0 || off+n > size {
		return fmt.Errorf("remote: range %d+%d outside %s (%d bytes)", off, n, key, size)
	}
	hdr := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", off, off+n-1)}
	published := 0
	var retryScratch []byte
	r.link.begin()
	var got int64
	defer func() { r.link.end(got) }()
	err := r.do(ctx, "get "+key, http.MethodGet, r.objectURL(key, ""), nil, hdr, func(resp *http.Response) error {
		switch resp.StatusCode {
		case http.StatusPartialContent:
			if err := checkContentRange(resp.Header.Get("Content-Range"), off, n, size); err != nil {
				return err
			}
		case http.StatusOK:
			if off != 0 || n != size {
				return errors.New("endpoint ignored the Range header")
			}
		case http.StatusRequestedRangeNotSatisfiable:
			return fmt.Errorf("range not satisfiable: the object is shorter than its recorded %d bytes", size)
		default:
			return remoteStatusError(resp)
		}
		if resp.ContentLength >= 0 && resp.ContentLength != n {
			return fmt.Errorf("Content-Length %d for a %d-byte range", resp.ContentLength, n)
		}
		var got int64
		for i, d := range dst {
			into := d
			if i < published {
				if len(retryScratch) < len(d) {
					retryScratch = make([]byte, len(d))
				}
				into = retryScratch[:len(d)]
			}
			k, err := io.ReadFull(resp.Body, into)
			got += int64(k)
			if err != nil {
				return remoteRetryable{fmt.Errorf("body ended after %d of %d bytes: %w", got, n, err)}
			}
			if i < published {
				if !bytes.Equal(into, d) {
					return errors.New("object bytes changed between attempts")
				}
				continue
			}
			if filled != nil {
				filled(i)
				published++
			}
		}
		if extra, _ := io.Copy(io.Discard, io.LimitReader(resp.Body, 1)); extra != 0 {
			return errors.New("body is longer than the requested range")
		}
		return nil
	})
	if err == nil {
		r.stats.Gets.Add(1)
		r.stats.GetBytes.Add(n)
		got = n
	}
	return err
}

func (r *remoteStore) acquireMA19(key string, first, last int64) ([]*remotePage, []int64) {
	pages := make([]*remotePage, 0, last-first+1)
	var owned []int64
	var hit, wait, miss int64
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := first; i <= last; i++ {
		k := remotePageKey{key, i}
		if p := r.pages[k]; p != nil {
			if p.prev != nil {
				if p.prev != &r.lru {
					r.lruUnlink(p)
					r.lruFront(p)
				}
				hit++
			} else {
				wait++
			}
			pages = append(pages, p)
			continue
		}
		p := &remotePage{k: k, ready: make(chan struct{})}
		r.pages[k] = p
		pages = append(pages, p)
		owned = append(owned, i)
		miss++
	}
	if hit > 0 {
		r.stats.PageHits.Add(hit)
	}
	if wait > 0 {
		r.stats.Waits.Add(wait)
	}
	if miss > 0 {
		r.stats.PageMisses.Add(miss)
	}
	return pages, owned
}

func (r *remoteStore) fillMA19(key string, size int64, pages []*remotePage, owned []int64, first int64) {
	var wg sync.WaitGroup
	maxPages := max(1, r.pieceBytes()/remotePageBytes)
	name := r.diskName(key)
	if name != "" {
		// Pages the disk cache holds intact are published without a request.
		kept := owned[:0]
		for _, idx := range owned {
			p := pages[idx-first]
			if data, ok := r.disk.get(name, idx, int(min(remotePageBytes, size-idx*remotePageBytes))); ok {
				p.data = data
				r.settle([]*remotePage{p}, nil)
				continue
			}
			kept = append(kept, idx)
		}
		owned = kept
	}
	for lo := 0; lo < len(owned); {
		hi := lo + 1
		for hi < len(owned) && owned[hi] == owned[hi-1]+1 && int64(hi-lo) < maxPages {
			hi++
		}
		pos := int(owned[lo] - first)
		run := pages[pos : pos+hi-lo]
		for _, p := range run {
			start := p.k.idx * remotePageBytes
			p.data = make([]byte, min(remotePageBytes, size-start))
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			var small [16][]byte
			dst := small[:0]
			if len(run) > len(small) {
				dst = make([][]byte, 0, len(run))
			}
			for _, p := range run {
				dst = append(dst, p.data)
			}
			done := 0 // pages are published as they arrive, so a reader need not wait for the whole GET
			err := r.getInto(context.Background(), key, size, run[0].k.idx*remotePageBytes, dst, func(i int) {
				if name != "" {
					r.disk.put(name, run[i].k.idx, run[i].data)
				}
				r.settle(run[i:i+1], nil)
				done = i + 1
			})
			if done < len(run) {
				r.settle(run[done:], cmp.Or(err, errors.New("remote: range ended early")))
			}
		}()
		lo = hi
	}
	wg.Wait()
}

func (r *remoteStore) objectURLMA19(key, query string) string {
	endpoint := strings.TrimRight(r.cfg.Endpoint, "/")
	root := r.keyRoot()
	if query != "" {
		return endpoint + "/" + r.cfg.Bucket + "/" + root + key + "?" + query
	}
	return endpoint + "/" + r.cfg.Bucket + "/" + root + key
}
