from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mods=set(sys.argv[3].split(','))
def run_scope(start,end,fn):
 global s
 a=s.index(start);b=s.index(end,a+len(start));whole=s;s=whole[a:b]
 fn()
 s=whole[:a]+s+whole[b:]
def r(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a[:90])
 s=s.replace(a,b)

if 'gapscratch' in mods:
 def gap():
  r('''	nwin := (tsize + wp.Window - 1) / wp.Window
	if nwin > ncDcoreWMaxFrames {
		return st, ncDcoreErrTooLarge
	}
''','')
  r('''	if _, err := dst.Write([]byte(ncDcore_wMagic)); err != nil {''','''	nwin:=tsize/wp.Window
	if tsize%wp.Window!=0{nwin++}
	if nwin>ncDcoreWMaxFrames{return st,ncDcoreErrTooLarge}
	if _, err := dst.Write([]byte(ncDcore_wMagic)); err != nil {''')
  r('''return make([]byte, wp.Window)''','''return make([]byte,min(wp.Window,tsize))''')
 run_scope('func ncDcoreWEncode','var ncDcore_crcTab',gap)

if 'gapfused' in mods:
 def gapindex():
  r('''	const chunk = 4 << 20
	var wg sync.WaitGroup''','''	const chunk = 4 << 20
	if workers==1{
		// The model gaps caller has one worker and owns an immutable
		// base buffer. Hash each owned chunk once, excluding its halo.
		buf:=make([]byte,min(size,int64(chunk+p.Window-1)))
		dig:=sha256.New()
		for start:=int64(0);start<size;start+=chunk{
			end:=min(start+chunk+int64(p.Window)-1,size)
			b:=buf[:end-start]
			if _,err:=ncDcore_readFull(base,b,start);err!=nil{return nil,err}
			dig.Write(b[:min(chunk,len(b))])
			x.BuildReads+=int64(len(b))
			if len(b)<p.Window{continue}
			h:=ncDcore_rollInit(b[:p.Window])
			owned:=min(int64(chunk),size-int64(p.Window)+1-start)
			for i:=int64(0);i<owned;i++{
				if x.sampled(h) && x.insertSeq(h,start+i){x.Anchors++}
				if i+1<owned{h=ncDcore_rollNext(h,b[i],b[i+int64(p.Window)],p.Window)}
			}
		}
		dig.Sum(x.SHA[:0])
		return x,nil
	}
	var wg sync.WaitGroup''')
 run_scope('func ncDcoreBuildWIndex','type ncDcore_chunkAnchors',gapindex)

if {'rangepos','wholepos'} & mods:
 def at():
  r('''	payload := make([]byte, wd.PLen)''','''	return s.decodeWindowAt(ctx,o,depth,ti,k,dst,pos)
}

// decodeWindowAt uses the checked position from the ordered directory walk.
func (s *ncNumcore_session) decodeWindowAt(ctx context.Context,o *ncNumcoreObject,depth,ti int,k int64,dst []byte,pos int64) error {
	if err:=ctx.Err();err!=nil{return err}
	t:=&o.T[ti]
	wd:=&t.W[k]
	payload := make([]byte, wd.PLen)''')
  r('''	wd := &t.W[k]
	pos := t.pOff''','''	pos := t.pOff''')
 run_scope('func (s *ncNumcore_session) decodeWindow','// readRef reads',at)

if 'rangepos' in mods:
 assert 'seeks' in mods
 def winpos():
  r('''	key := ncNumcore_winKey{o.FileSHA, ti, k}''','''	return s.windowAt(ctx,o,depth,ti,k,-1)
}
func (s *ncNumcore_session) windowAt(ctx context.Context,o *ncNumcoreObject,depth,ti int,k,pos int64)([]byte,error){
	key := ncNumcore_winKey{o.FileSHA, ti, k}''')
  r('''	if err := s.decodeWindow(ctx, o, depth, ti, k, out); err != nil {
		return nil, err
	}''','''	var err error
	if pos>=0 {err=s.decodeWindowAt(ctx,o,depth,ti,k,out,pos)}else{err=s.decodeWindow(ctx,o,depth,ti,k,out)}
	if err!=nil {return nil,err}''')
 run_scope('func (s *ncNumcore_session) window','// decodeWindow reads',winpos)

def whole():
 if 'wholepos' in mods:
  r('''		k   int64
		out []byte''','''		k   int64
		pos int64
		out []byte''')
  r('''			for k := range t.W {
				j := &job{ti: ti, k: int64(k)}''','''			pos:=t.pOff
			for k := range t.W {
				j := &job{ti: ti, k: int64(k),pos:pos}
				pos+=t.W[k].PLen''')
  r('''j.err = s.decodeWindow(ctx, o, 0, j.ti, j.k, j.out)''','''j.err = s.decodeWindowAt(ctx, o, 0, j.ti, j.k, j.out,j.pos)''')
 if 'pool' in mods:
  r('''		out []byte
		err error''','''		out []byte
		buf *[]byte
		err error''')
  r('''	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {''','''	var wg sync.WaitGroup
	pool:=sync.Pool{New:func()any{return new([]byte)}}
	for i := 0; i < workers; i++ {''')
  r('''				j.out = make([]byte, n)''','''				j.buf=pool.Get().(*[]byte)
				if int64(cap(*j.buf))<n{*j.buf=make([]byte,n)}
				j.out=(*j.buf)[:n]''')
  r('''				first = emit(it.j.out)
			}
		}''','''				first = emit(it.j.out)
			}
			// Writer.Write no longer uses this worker buffer.
			pool.Put(it.j.buf)
		}''')
run_scope('func (o *ncNumcoreObject) DecodeTo','// ReadRange returns',whole)

def ranges():
 if 'seeks' in mods:
  r('''	out := make([]byte, n)''','''	if n==0{return []byte{},s.stats(o),nil}
	out := make([]byte, n)''')
  r('''		for k := range t.W {
			lo := t.Off + int64(k)*wb''','''		if len(t.W)==0{continue}
		k0:=int(max(0,(off-t.Off)/wb))
		k1:=int(min(int64(len(t.W)),1+(end-1-t.Off)/wb))
		for k:=k0;k<k1;k++ {
			lo := t.Off + int64(k)*wb''')
 if 'rangepos' in mods:
  r('''		for k:=k0;k<k1;k++ {
			lo := t.Off + int64(k)*wb''','''		p:=t.pOff
		for _,entry:=range t.W[:k0] {p+=entry.PLen}
		for k:=k0;k<k1;k++ {
			pos:=p
			p+=t.W[k].PLen
			lo := t.Off + int64(k)*wb''')
  r('''s.window(ctx, o, 0, ti, int64(k))''','''s.windowAt(ctx, o, 0, ti, int64(k),pos)''')
 if 'direct' in mods:
  assert 'rangepos' in mods
  r('''			jobs = append(jobs, func() error {
				return fill(lo, hi, func(a, b int64) ([]byte, error) {''','''			jobs = append(jobs, func() error {
				// A completely covered authenticated output window is
				// private until this range succeeds; decode into it directly.
				if lo>=off && hi<=end{return s.decodeWindowAt(ctx,o,0,ti,int64(k),out[lo-off:hi-off],pos)}
				return fill(lo, hi, func(a, b int64) ([]byte, error) {''')
run_scope('func (o *ncNumcoreObject) ReadRange','// ncNumcoreDecodeTokens bounds',ranges)

if 'tokens' in mods:
 def queue():
  r('''				ncNumcoreDecodeTokens <- struct{}{}
				err := jobs[i]()''','''				select {
				case ncNumcoreDecodeTokens<-struct{}{}:
				case <-ctx.Done():return
				}
				err := jobs[i]()''')
 run_scope('func ncNumcore_runJobs','// DType is the element',queue)

if 'rawfast' in mods:
 def raw():
  r("""	payload := make([]byte, wd.PLen)
	if err := ncNumcore_readFull(o.r, payload, pos); err != nil {""","""	var payload []byte
	stored:=wd.Mode==ncNumcoreMRaw && wd.Coder==ncNumcoreCStore && wd.PLen==int64(len(dst))
	if stored {
		// A raw, stored window is already in decoded order. The window
		// digest below still authenticates the read before exposing bytes.
		payload=dst
	}else{payload=make([]byte,wd.PLen)}
	if err := ncNumcore_readFull(o.r, payload, pos); err != nil {""")
  r("""	if err := ncNumcore_rebuild(ctx, t, wd, k, payload, dst, base, aux); err != nil {
		return err
	}""","""	if !stored {
		if err:=ncNumcore_rebuild(ctx,t,wd,k,payload,dst,base,aux);err!=nil{return err}
	}""")
 run_scope('func (s *ncNumcore_session) decodeWindow','// readRef reads',raw)

if 'gapstats' in mods:
 def drop():
  r("""				s.mu.Lock()
				s.payloadRead += o.GapPLen
				s.mu.Unlock()
""","")
 run_scope('func (o *ncNumcoreObject) ReadRange','// ncNumcoreDecodeTokens bounds',drop)
 def accumulate():
  r("""	var out []byte
	var err error""","""	s.mu.Lock()
	s.payloadRead+=o.GapPLen
	s.mu.Unlock()
	var out []byte
	var err error""")
 run_scope('func (s *ncNumcore_session) gapsOf','// Gap deltas reuse',accumulate)

if 'typederr' in mods:
 def errors():
  r("""	var first atomic.Value""","""	var once sync.Once
	var first error""")
  r("""					first.CompareAndSwap(nil, err)
					cancel()""","""					once.Do(func(){first=err;cancel()})""")
  r("""	if e := first.Load(); e != nil {
		return e.(error)
	}""","""	if first!=nil{return first}""")
 run_scope('func ncNumcore_runJobs','// DType is the element',errors)

if 'sparsepos' in mods:
 def geom():
  r("""	pOff     int64 // payload offset of window 0
}""","""	pOff     int64 // payload offset of window 0
	pGroup   []int64 // optional immutable checkpoint every 64 payloads
}

const ncNumcorePayloadStride=64
func(t *ncNumcoreTDir) payloadAt(k int64) int64 {
 p:=t.pOff
 var start int64
 if len(t.pGroup)>0 {
  at:=k/ncNumcorePayloadStride
  p=t.pGroup[at]
  start=at*ncNumcorePayloadStride
 }
 for i:=start;i<k;i++{p+=t.W[i].PLen}
 return p
}""")
 run_scope('type ncNumcoreTDir struct','type ncNumcoreBaseInfo',geom)
 def reader():
  r("""		t.W = make([]ncNumcoreWDir, nw)
		for k := range t.W {
			wd := &t.W[k]""","""		t.W = make([]ncNumcoreWDir, nw)
		if nw>=2*ncNumcorePayloadStride {
			t.pGroup=make([]int64,1+(nw-1)/ncNumcorePayloadStride)
		}
		for k := range t.W {
			if len(t.pGroup)>0 && k%ncNumcorePayloadStride==0 {t.pGroup[k/ncNumcorePayloadStride]=pos}
			wd := &t.W[k]""")
 run_scope('func ncNumcoreOpenObject','func (wd *ncNumcoreWDir) valid',reader)
 def position():
  r("""	pos := t.pOff
	for i := int64(0); i < k; i++ {
		pos += t.W[i].PLen
	}""","""	pos:=t.payloadAt(k)""")
 run_scope('func (s *ncNumcore_session) decodeWindow','// readRef reads',position)
 if 'rangepos' in mods:
  def start():
   r("""		p:=t.pOff
		for _,entry:=range t.W[:k0] {p+=entry.PLen}""","""		p:=t.payloadAt(int64(k0))""")
  run_scope('func (o *ncNumcoreObject) ReadRange','// ncNumcoreDecodeTokens bounds',start)

Path(sys.argv[2]).write_text(s)
