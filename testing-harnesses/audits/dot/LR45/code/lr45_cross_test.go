package main

// row-backed whole-page equivalence even when a page straddles chunk
// boundaries. A small dictionary remembers representatives keyed by identical
// first chunk fragment. Before an alias is admitted it compares the complete
// descriptor sequence, including boundaries, not another probabilistic key.
func lr45CrossChunkAliases(refs []chunkRef, size, step int64) []dwDcoreWAlias {
	if step <= 0 || size <= 0 || len(refs) < 2 || len(refs) > 1<<16 || size/step > 1<<16 {
		return nil
	}
	var total int64
	for _, r := range refs {
		if r.Length <= 0 || total > size-r.Length {
			return nil
		}
		if _, e := decodeHexSHA256(r.SHA256); e != nil {
			return nil
		}
		total += r.Length
	}
	if total != size {
		return nil
	}
	type key struct {
		ref chunkRef
		off int64
	}
	type rep struct {
		page int64
		row  int
	}
	const alternatives = 2
	first := map[key][alternatives]rep{}
	same := func(a, b int, off int64) bool {
		left := step
		for left > 0 {
			if a >= len(refs) || b >= len(refs) || refs[a] != refs[b] {
				return false
			}
			take := min(refs[a].Length-off, left)
			left -= take
			a++
			b++
			off = 0
		}
		return true
	}
	out := []dwDcoreWAlias{}
	ci := 0
	var at int64
	for page := int64(0); page < size/step; page++ {
		off := page * step
		for off >= at+refs[ci].Length {
			at += refs[ci].Length
			ci++
		}
		skip := off - at
		k := key{refs[ci], skip}
		p, ok := first[k]
		selected := -1
		if ok {
			for i, r := range p {
				if r.row >= 0 && same(r.row, ci, skip) {
					selected = i
					break
				}
			}
		}
		if selected < 0 {
			if !ok {
				first[k] = [alternatives]rep{{page, ci}, {0, -1}}
			} else if p[1].row < 0 {
				p[1] = rep{page, ci}
				first[k] = p
			}
			continue
		}
		candidate := p[selected].page
		if n := len(out); n > 0 && out[n-1].end == page && out[n-1].canonical+page-out[n-1].start == candidate {
			out[n-1].end++
		} else {
			out = append(out, dwDcoreWAlias{page, page + 1, candidate})
		}
	}
	return out
}
