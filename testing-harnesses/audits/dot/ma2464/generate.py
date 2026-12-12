from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) runWhole(');b=s.index('\n// =============================================================================',a)
stock=s[a:b];c=stock.index('\tdata := make([][]byte, len(p.reads))')
new=stock[:c]+'''	// Only already-consumed reads with later uses need storage beyond
	// the bounded reader window. Queue jobs own their slice references.
	type readResult struct {
		data []byte
		err  error
		left int32
		ready bool
	}
	var retained map[int32]readResult
	consume := func(r int32, fresh readResult) readResult {
		out := fresh
		if fresh.ready {
			out.left = p.uses[r]
		} else {
			out = retained[r]
		}
		if out.left--; out.left>0 {
			if retained==nil { retained=make(map[int32]readResult) }
			retained[r]=out
		} else if !fresh.ready{
			delete(retained,r)
		}
		return out
	}
	pre := s.newWholePrefetch()
	if workers <= 1 {
		h := &packHandles{}
		defer h.close()
		next := int32(0)
		for q, j := range p.seqM {
			r := p.seqR[q]
			var fresh readResult
			if r == next {
				pre.at(tbl, p, int(r))
				fresh.data, fresh.err = s.casReadH(tbl.keys[p.reads[r]], nil, h)
				fresh.ready = true
				next++
			}
			out := consume(r,fresh)
			feed(int(j), out.data,out.err)
		}
		return
	}
	// Readers claim sequential ordinals in a ring. Clear the slot under
	// the lock before consumption advances and another reader can reuse it.
	var mu sync.Mutex
	cond := sync.NewCond(&mu)
	var claimed, consumed int
	stop := false
	window := 2 * workers
	ring := make([]readResult, min(window,len(p.reads)))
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
				mu.Unlock()
				d, err := s.casReadH(tbl.keys[p.reads[r]], nil, h)
				mu.Lock()
				ring[r%len(ring)] = readResult{data:d,err:err,ready:true}
				cond.Broadcast()
				mu.Unlock()
			}
		}()
	}
'''+stock[stock.index('\t// hashers: member'):stock.index('\tnext := int32(0)',stock.index('\t// hashers: member'))]+'''	next := int32(0)
	for q, j := range p.seqM {
		r := p.seqR[q]
		var fresh readResult
		if r == next {
			pre.at(tbl, p, int(r))
			mu.Lock()
			slot:= &ring[int(r)%len(ring)]
			for !slot.ready {
				cond.Wait()
			}
			fresh = *slot
			*slot = readResult{}
			consumed = int(r) + 1
			cond.Broadcast()
			mu.Unlock()
			next++
		}
		out:=consume(r,fresh)
		chans[int(j)%workers] <- job{int32(j),out.data,out.err}
	}
'''+stock[stock.index('\tfor _, c := range chans'):]
clean=s[:a]+new+s[b:]
Path(sys.argv[2]).write_text(clean)
sig=stock.splitlines()[0]
assert new.count(sig)==1
test=new.replace(sig,'var ma2464Mode int\n\n'+sig+'\n\tif ma2464Mode != 2 { s.ma2464StockRunWhole(tbl,ms,p,workers,report); return }',1)
p.write_text(s[:a]+stock.replace('func (s *Store) runWhole(', 'func (s *Store) ma2464StockRunWhole(',1)+test+s[b:])
