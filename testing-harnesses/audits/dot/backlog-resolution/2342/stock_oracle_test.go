package main
import("bytes")
func (s *Store) stageStock2342(b *packBuilder, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, tmpl *packCompressor, workers int, pause func(int64) error, observed func(int)) error {
	windowEnd := func(lo int) int {
		hi, bytes := lo, int64(0)
		for hi < len(batch) && hi-lo < stageWindowRecords && (hi == lo || bytes+batch[hi].size <= stageWindowBytes) {
			bytes += batch[hi].size
			hi++
		}
		return hi
	}
	prepare := func(lo, hi, workers int) []stagedRecord {
		out := make([]stagedRecord, hi-lo)
		parallelForState(hi-lo, workers, 1, func() *packCompressor {
			if tmpl == nil {
				return nil
			}
			c, ok := stageCompressors.Get().(*packCompressor)
			if !ok {
				c = newPackCompressor()
			}
			c.blockLog, c.blk, c.preset, c.native, c.carry, c.static, c.num, c.ref = tmpl.blockLog, tmpl.blk, tmpl.preset, tmpl.native, tmpl.carry, tmpl.static, tmpl.num, tmpl.ref
			c.tab, c.code = tmpl.tab, tmpl.code
			return c
		}, func(c *packCompressor) {
			if c != nil {
				c.blk, c.dfor, c.preset, c.native, c.carry, c.static, c.num, c.ref = nil, nil, false, false, nil, false, false, nil
				c.tab, c.code = false, false
				stageCompressors.Put(c)
			}
		}, func(comp *packCompressor, k int) {
			r := &out[k]
			if payload, logical, codec, ok := comp.carried(batch[lo+k].sum); ok {
				r.payload, r.codec, r.logical = payload, codec, logical
				return
			}
			r.data, r.err = read(batch[lo+k].sum)
			if r.err != nil {
				return
			}

			r.logical = len(r.data)
			if comp != nil && comp.ref != nil {
				comp.prior, comp.priorCodec = comp.carry.priorAlone(batch[lo+k].sum, comp)
				defer func() { comp.prior = nil }()
			}
			payload, codec := comp.encode(r.data)
			if codec != packCodecRaw {
				payload = bytes.Clone(payload) // the encoder reuses its buffer
			}
			r.payload, r.codec = payload, codec
		})
		return out
	}
	type window struct {
		lo   int
		recs []stagedRecord
	}
	start := func(lo int) <-chan window {
		ch := make(chan window, 1)
		hi := windowEnd(lo)
		if tmpl != nil && tmpl.fanout != nil && tmpl.fanout(workers) == 1 {
			// Narrowed: encode in the stage goroutine, not ahead of it,
			// so the pass occupies one core.
			ch <- window{lo, prepare(lo, hi, 1)}
			return ch
		}
		go func() { ch <- window{lo, prepare(lo, hi, workers)} }()
		return ch
	}
	var pending <-chan window
	// Every exit waits for the window being prepared, a panic unwinding
	// through addEncoded included (DF55): its workers read tmpl, batch and
	// the store, which the callers' deferred restores and cleanup change.
	// Before, a panic left the window running: the race detector reports
	// the deferred restore of tmpl against a worker's read, and the P3
	// crash-point test failed with a runtime heap fault in 7-8 of 80 runs.
	defer func() {
		if pending != nil {
			<-pending
		}
	}()
	if len(batch) > 0 {
		pending = start(0)
	}
	for pending != nil {
		w := <-pending
		pending = nil
		if pause != nil {
			var workBytes int64
			for _, record := range w.recs {
				workBytes += int64(record.logical)
			}
			if err := pause(workBytes); err != nil {
				return err
			}
		}
		if next := w.lo + len(w.recs); next < len(batch) {
			pending = start(next)
		}
		for k, r := range w.recs {
			c := batch[w.lo+k]
			if r.err != nil {
				if serr := skip(c, r.err); serr != nil {
					return serr // the deferred wait lets the prepared window finish before the caller removes the staging file
				}
				continue
			}
			b.addEncoded(c.sum, r.logical, r.payload, r.codec)
            if observed!=nil{observed(w.lo+k)}
			if b.limitHit {
				return errMaintStageBudget
			}
		}
	}
	return nil
}
func (s *Store) stagePrefix2342(b *packBuilder, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, tmpl *packCompressor, workers int, pause func(int64) error, observed func(int)) error {
 if pause!=nil{return s.stageRecordsParallel(b,batch,read,skip,tmpl,workers,pause)}
	windowEnd := func(lo int) int {
		hi, bytes := lo, int64(0)
		for hi < len(batch) && hi-lo < stageWindowRecords && (hi == lo || bytes+batch[hi].size <= stageWindowBytes) {
			bytes += batch[hi].size
			hi++
		}
		return hi
	}
	prepare := func(lo, hi, workers int, out []stagedRecord, ready []chan struct{}) {
		parallelForState(hi-lo, workers, 1, func() *packCompressor {
			if tmpl == nil {
				return nil
			}
			c, ok := stageCompressors.Get().(*packCompressor)
			if !ok {
				c = newPackCompressor()
			}
			c.blockLog, c.blk, c.preset, c.native, c.carry, c.static, c.num, c.ref = tmpl.blockLog, tmpl.blk, tmpl.preset, tmpl.native, tmpl.carry, tmpl.static, tmpl.num, tmpl.ref
			c.tab, c.code = tmpl.tab, tmpl.code
			return c
		}, func(c *packCompressor) {
			if c != nil {
				c.blk, c.dfor, c.preset, c.native, c.carry, c.static, c.num, c.ref = nil, nil, false, false, nil, false, false, nil
				c.tab, c.code = false, false
				stageCompressors.Put(c)
			}
		}, func(comp *packCompressor, k int) {
			defer close(ready[k])
			r := &out[k]
			if payload, logical, codec, ok := comp.carried(batch[lo+k].sum); ok {
				r.payload, r.codec, r.logical = payload, codec, logical
				return
			}
			r.data, r.err = read(batch[lo+k].sum)
			if r.err != nil {
				return
			}

			r.logical = len(r.data)
			if comp != nil && comp.ref != nil {
				comp.prior, comp.priorCodec = comp.carry.priorAlone(batch[lo+k].sum, comp)
				defer func() { comp.prior = nil }()
			}
			payload, codec := comp.encode(r.data)
			if codec != packCodecRaw {
				payload = bytes.Clone(payload) // the encoder reuses its buffer
			}
			r.payload, r.codec = payload, codec
		})
	}
 type win struct {lo int; recs []stagedRecord; ready []chan struct{}; done chan struct{}}
 start:=func(lo int)*win{
  hi:=windowEnd(lo);w:=&win{lo:lo,recs:make([]stagedRecord,hi-lo),ready:make([]chan struct{},hi-lo),done:make(chan struct{})}
  for k:=range w.ready{w.ready[k]=make(chan struct{})}
  if tmpl!=nil&&tmpl.fanout!=nil&&tmpl.fanout(workers)==1{prepare(lo,hi,1,w.recs,w.ready);close(w.done);return w}
  go func(){defer close(w.done);prepare(lo,hi,workers,w.recs,w.ready)}()
  return w
 }
 var cur,next *win
 defer func(){if cur!=nil{<-cur.done};if next!=nil{<-next.done}}()
 if len(batch)>0{cur=start(0)}
 for cur!=nil{
  for k:=range cur.recs{
   <-cur.ready[k]
   // If all current workers have finished, overlap the remaining writes
   // with the next ordinary bounded window, exactly as stock does.
   if next==nil{select{case <-cur.done:if at:=cur.lo+len(cur.recs);at<len(batch){next=start(at)};default:}}
   r:=cur.recs[k];c:=batch[cur.lo+k]
   if r.err!=nil{if e:=skip(c,r.err);e!=nil{return e};continue}
   b.addEncoded(c.sum,r.logical,r.payload,r.codec)
   if observed!=nil{observed(cur.lo+k)}
   if b.limitHit{return errMaintStageBudget}
  }
  <-cur.done
  if next==nil {if at:=cur.lo+len(cur.recs);at<len(batch){next=start(at)}}
  cur,next=next,nil
 }
 return nil
}

