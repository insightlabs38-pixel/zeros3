package main

import (
	"bytes"
	"io"
	"sync"
)

type pqGauge1889 struct {
	mu                                                     sync.Mutex
	cur, peak, cacheCur, cachePeak, n, countPeak, fallback int64
}

func (g *pqGauge1889) acquire(charge, cached, cap int64) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if cap > 0 && charge > cap-g.cur {
		return false
	}
	g.cur += charge
	g.cacheCur += cached
	g.n++
	g.peak = max(g.cur, g.peak)
	g.cachePeak = max(g.cacheCur, g.cachePeak)
	g.countPeak = max(g.countPeak, g.n)
	return true
}
func (g *pqGauge1889) release(charge, cached int64) {
	g.mu.Lock()
	g.cur -= charge
	g.cacheCur -= cached
	g.n--
	g.mu.Unlock()
}
func (g *pqGauge1889) serial() { g.mu.Lock(); g.fallback++; g.mu.Unlock() }
func refPQQueue1889(w io.Writer, rec *repPQRecipe, get repPQGetter, off, n int64, lim repPQLimits, memo *repPQpageMemo, bounded bool, capBytes int64, gauge *pqGauge1889) (repPQRangeStats, error) {
	if off < 0 || n < 0 || off > rec.Size || n > rec.Size-off {
		return repPQRangeStats{}, repPQrecipeErr("range [%d,+%d) outside the %d byte file", off, n, rec.Size)
	}
	d := repPQnewDecoder(rec, get, lim)
	end := off + n
	// first overlapping segment by binary search over the derived offsets
	lo, hi := 0, len(rec.Segs)
	for lo < hi {
		m := (lo + hi) / 2
		if rec.Segs[m].Off+rec.Segs[m].Total <= off {
			lo = m + 1
		} else {
			hi = m
		}
	}
	// Pages whose compression needs the exact Brotli or LZ4 replay are expensive and independent of one another:
	// their replays run in a window of at most `workers` pages (the values of a page are still read in order), and
	// the bytes leave in file order. A failing page ends the output exactly where the serial loop would have.
	workers := repPQreplayWorkers()
	type pending struct {
		a, z           int64
		b              []byte
		err            error
		done           chan struct{}
		charge, cached int64
	}
	var q []*pending
	emit := func(p *pending) error {
		<-p.done
		if p.err != nil {
			return p.err
		}
		_, err := w.Write(p.b[p.a:p.z])
		p.b = nil
		return err
	}
	drain := func(keep int) error {
		var first error
		for len(q) > keep {
			if first != nil {
				<-q[0].done // nothing after the failing page is written; wait for the replays still running
			} else if err := emit(q[0]); err != nil {
				first, keep = err, 0
			}
			gauge.release(q[0].charge, q[0].cached)
			q = q[1:]
		}
		return first
	}
	for si := lo; si < len(rec.Segs) && rec.Segs[si].Off < end; si++ {
		s := &rec.Segs[si]
		if s.Total == 0 {
			continue
		}
		a, z := max(off, s.Off)-s.Off, min(end, s.Off+s.Total)-s.Off
		hard := (s.Kind == repPQSegData || s.Kind == repPQSegDict) && s.Comp >= repPQcompHard
		admit := hard && memo != nil && (a > 0 || z < s.Total)
		if b := memo.get(si, s.Total); hard && b != nil {
			if workers > 1 {
				if bounded {
					if err := drain(workers - 1); err != nil {
						return d.stats, err
					}
				}
				p := &pending{a: a, z: z, b: b, done: make(chan struct{}), cached: int64(len(b))}
				gauge.acquire(0, p.cached, 0)
				close(p.done)
				q = append(q, p)
				continue
			}
			if err := drain(0); err != nil {
				return d.stats, err
			}
			if _, err := w.Write(b[a:z]); err != nil {
				return d.stats, err
			}
			continue
		}
		if workers > 1 && hard {
			if err := drain(workers - 1); err != nil {
				return d.stats, err
			}
			j, err := d.pagePrep(si)
			if err != nil {
				drain(0)
				return d.stats, err
			}
			charge := int64(len(j.values)) + int64(len(j.levels)) + s.Total
			if !gauge.acquire(charge, 0, capBytes) {
				if err := drain(0); err != nil {
					return d.stats, err
				}
				if !gauge.acquire(charge, 0, capBytes) {
					gauge.serial()
					repPQreplayTokens <- struct{}{}
					b, e := repPQpageFinish(repPQNewCompressor(repPQCodecNone, d.lim), j)
					<-repPQreplayTokens
					if e != nil {
						return d.stats, e
					}
					if int64(len(b)) != s.Total {
						return d.stats, repPQrecipeErr("segment rebuilt as %d bytes, expected %d", len(b), s.Total)
					}
					if admit {
						memo.put(si, b)
					}
					if _, e = w.Write(b[a:z]); e != nil {
						return d.stats, e
					}
					continue
				}
			}
			j.values, j.levels = bytes.Clone(j.values), bytes.Clone(j.levels) // the stream cursors reuse their buffers for the next page
			p := &pending{a: a, z: z, done: make(chan struct{}), charge: charge}
			q = append(q, p)
			total := s.Total
			go func() {
				defer close(p.done)
				repPQreplayTokens <- struct{}{}
				defer func() { <-repPQreplayTokens }()
				b, err := repPQpageFinish(repPQNewCompressor(repPQCodecNone, d.lim), j)
				if err == nil && int64(len(b)) != total {
					err = repPQrecipeErr("segment rebuilt as %d bytes, expected %d", len(b), total)
				}
				if err == nil && admit {
					memo.put(si, b)
				}
				p.b, p.err = b, err
			}()
			continue
		}
		if err := drain(0); err != nil {
			return d.stats, err
		}
		if s.Frags != nil && (a > 0 || z < s.Total) {
			if err := d.segRange(si, a, z, w); err != nil {
				return d.stats, err
			}
			d.stats.Pages++
			continue
		}
		if s.ZCk != nil && (a > 0 || z < s.Total) {
			if err := d.zstdRange(si, a, z, w); err != nil { // the page counts once, in pagePrep
				return d.stats, err
			}
			continue
		}
		// The opaque payload is already authenticated by the normal getter. A
		// nonempty range wholly in one half need not concatenate the page.
		if s.Kind == repPQSegOpaque && a < z {
			h := int64(len(s.Hdr))
			clippedCross := a < h && z > h && z-a < s.Total && z-a <= 256<<10
			if (z <= h || a >= h || clippedCross) && s.Total == h+int64(s.Page.Comp) {
				payload, err := d.fetch(s.Member, int64(s.Page.Comp))
				if err != nil {
					return d.stats, err
				}
				part := s.Hdr
				if clippedCross {
					part = make([]byte, z-a)
					at := copy(part, s.Hdr[a:])
					copy(part[at:], payload[:z-h])
					a, z = 0, int64(len(part))
				} else if a >= h {
					part, a, z = payload, a-h, z-h
				}
				if _, err := w.Write(part[a:z]); err != nil {
					return d.stats, err
				}
				continue
			}
		}
		b, err := d.seg(si)
		if err != nil {
			return d.stats, err
		}
		if int64(len(b)) != s.Total {
			return d.stats, repPQrecipeErr("segment %d rebuilt as %d bytes, expected %d", si, len(b), s.Total)
		}
		if admit {
			memo.put(si, bytes.Clone(b))
		}
		if _, err := w.Write(b[a:z]); err != nil {
			return d.stats, err
		}
	}
	if err := drain(0); err != nil {
		return d.stats, err
	}
	return d.stats, nil
}
