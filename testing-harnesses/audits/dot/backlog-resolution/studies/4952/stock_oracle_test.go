package main

import "slices"

func (c *verifiedBodyCache) putLockedStock4952(key verifiedReplayRevision, data []byte, elapsed int64, price func(verifiedReplayRevision, int64, int) float64) {
	n := cap(data)
	if len(data) == 0 || n > c.limit || c.cache[key] != nil {
		c.stats.Refused++
		return
	}
	if c.size > c.limit-n || len(c.cache) >= verifiedBodyMaxEntries {
		type candidate struct {
			key  verifiedReplayRevision
			body *verifiedBody
			rank float64
		}
		victims := make([]candidate, 0, len(c.cache))
		for k, body := range c.cache {
			if body.refs > 0 {
				continue
			}
			rank := float64(body.seq)
			if price != nil {
				rank = price(k, body.buildNS, cap(body.data))
			}
			victims = append(victims, candidate{k, body, rank})
		}
		slices.SortFunc(victims, func(a, b candidate) int {
			if a.rank < b.rank || a.rank == b.rank && a.body.seq < b.body.seq {
				return -1
			}
			if a.rank > b.rank || a.rank == b.rank && a.body.seq > b.body.seq {
				return 1
			}
			return 0
		})
		var reclaimed int
		var displaced float64
		var needed int
		for c.size-reclaimed > c.limit-n || len(c.cache)-needed >= verifiedBodyMaxEntries {
			if needed == len(victims) {
				c.stats.Refused++
				return
			}
			v := victims[needed]
			reclaimed += cap(v.body.data)
			displaced += v.rank * float64(cap(v.body.data))
			needed++
		}
		if price != nil && price(key, elapsed, n)*float64(n) <= displaced {
			c.stats.Refused++
			return
		}
		for _, v := range victims[:needed] {
			delete(c.cache, v.key)
			c.stats.Evicted++
		}
		c.size -= reclaimed
	}
	c.cache[key] = &verifiedBody{data: data, seq: c.clock, buildNS: elapsed}
	c.size += n
	c.stats.Inserted++
	c.stats.Resident = c.size
	c.stats.Peak = max(c.stats.Peak, c.size)
}
