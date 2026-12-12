from pathlib import Path
import sys,subprocess

p=Path(sys.argv[1])
root=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(root/'lr712'/'generate.py'),str(p)],check=True)
s=p.read_text().replace('lr712','lr715')
s=s.replace('var lr715Deferred atomic.Int64','''var lr715SliceHits atomic.Int64
var lr715Budget atomic.Int64
var lr715SpanMu sync.Mutex
var lr715SpanCache clockShard[[]byte]

func lr715SpanReset(){
 lr715SpanMu.Lock()
 lr715SpanCache=clockShard[[]byte]{}
 lr715SpanCache.init(lr715Budget.Load())
 lr715SpanMu.Unlock()
}
func lr715SpanKey(m *manifestReader,loc packLoc,sum [32]byte,lo,hi int64)([32]byte,bool){
 if !lr715Hold.Load() || !m.admit || hi-lo>4096 || 8*(hi-lo)>int64(loc.logical) || !isBlockedCodec(loc.codec){
  return [32]byte{},false
 }
 path:=m.pr.st.packs[loc.pack].path
 if remoteBodyAt(path)==nil || m.cc.epoch.Load()!=m.epoch || m.s.auth.gen.Load()!=m.agen || m.cc.retired.has(m.m.sha){
  return [32]byte{},false
 }
 var buf [128]byte
 scope:=sha256.Sum256([]byte(m.s.root+"\\x00"+path))
 copy(buf[0:32],scope[:])
 copy(buf[32:64],sum[:])
 copy(buf[64:96],m.m.sha[:])
 binary.LittleEndian.PutUint64(buf[96:104],uint64(lo))
 binary.LittleEndian.PutUint64(buf[104:112],uint64(hi))
 binary.LittleEndian.PutUint64(buf[112:120],m.epoch)
 binary.LittleEndian.PutUint64(buf[120:128],m.agen)
 return sha256.Sum256(buf[:]),true
}
func lr715SpanGet(key [32]byte) []byte{
 lr715SpanMu.Lock()
 defer lr715SpanMu.Unlock()
 e:=lr715SpanCache.getLocked(key)
 if e==nil{return nil}
 if e.expired(){lr715SpanCache.removeLocked(e);return nil}
 lr715SliceHits.Add(1)
 return e.val
}
func lr715SpanPut(m *manifestReader,key [32]byte,data []byte){
 if m.cc.epoch.Load()!=m.epoch || m.s.auth.gen.Load()!=m.agen || m.cc.retired.has(m.m.sha){return}
 lr715SpanMu.Lock()
 defer lr715SpanMu.Unlock()
 if lr715SpanCache.getLocked(key)==nil && m.cc.epoch.Load()==m.epoch && m.s.auth.gen.Load()==m.agen{
  cp:=bytes.Clone(data)
  lr715SpanCache.insertLocked(key,cp,int64(len(cp))+128,lr715SpanCache.gen)
 }
}
func lr715SpanBytes()int64{
 lr715SpanMu.Lock()
 defer lr715SpanMu.Unlock()
 return lr715SpanCache.bytes
}''')
a=s.index('func (m *manifestReader) span(');b=s.index('\n// primary is the packed record',a);q=s[a:b]
x=q.index('if m.admit && m.cc.repeat(&sum)');y=q.index('\n\tm.prefetchRemote',x)
q=q[:x]+'''key,cacheSpan:=lr715SpanKey(m,loc,sum,lo,hi)
 if cacheSpan{
  if out:=lr715SpanGet(key);out!=nil{return out,true}
 }
 if m.admit && m.cc.repeat(&sum){
  lr715RepeatPromoted.Add(1)
  return nil,false
 }
'''+q[y:]
q=q.replace('return data[lo-at : hi-at], true','out:=data[lo-at:hi-at]\n if cacheSpan{lr715SpanPut(m,key,out)}\n return out,true')
assert 'lr715Deferred' not in q
p.write_text(s[:a]+q+s[b:])
