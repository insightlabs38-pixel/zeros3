from pathlib import Path
import subprocess
import sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'lr715'/'generate.py'),str(p)],check=True)
s=p.read_text().replace('lr715','lr716')
needle='type Store struct {'
assert s.count(needle)==1
s=s.replace(needle,needle+'\n lr716Ranges lr716RangeState')
a=s.index('var lr716SliceHits');b=s.index('type remoteStore struct {',a)
s=s[:a]+'''var lr716SliceHits atomic.Int64
var lr716AlreadyDecoded, lr716RepeatPromoted, lr716Spans atomic.Int64
var lr716Budget atomic.Int64

type lr716RangeState struct{
 mu sync.Mutex
 cache *clockShard[[]byte]
}
func lr716SpanKey(m *manifestReader,loc packLoc,sum [32]byte,lo,hi int64)([32]byte,bool){
 if !lr716Hold.Load() || !m.admit || hi-lo>4096 || 8*(hi-lo)>int64(loc.logical) || !isBlockedCodec(loc.codec){
  return [32]byte{},false
 }
 p:=m.pr.st.packs[loc.pack]
 if len(p.id)!=64||remoteBodyAt(p.path)==nil||m.cc.epoch.Load()!=m.epoch||m.s.auth.gen.Load()!=m.agen||m.cc.retired.has(m.m.sha){
  return [32]byte{},false
 }
 var buf [160]byte
 copy(buf[0:64],p.id)
 copy(buf[64:96],sum[:])
 copy(buf[96:128],m.m.sha[:])
 binary.LittleEndian.PutUint64(buf[128:136],uint64(lo))
 binary.LittleEndian.PutUint64(buf[136:144],uint64(hi))
 binary.LittleEndian.PutUint64(buf[144:152],m.epoch)
 binary.LittleEndian.PutUint64(buf[152:160],m.agen)
 return sha256.Sum256(buf[:]),true
}
func lr716SpanGet(s *Store,key [32]byte)[]byte{
 state:=&s.lr716Ranges
 state.mu.Lock()
 defer state.mu.Unlock()
 if state.cache==nil{return nil}
 e:=state.cache.getLocked(key)
 if e==nil{return nil}
 if e.expired(){state.cache.removeLocked(e);return nil}
 lr716SliceHits.Add(1)
 return e.val
}
func lr716SpanPut(m *manifestReader,key [32]byte,data []byte){
 if m.cc.epoch.Load()!=m.epoch || m.s.auth.gen.Load()!=m.agen || m.cc.retired.has(m.m.sha){return}
 state:=&m.s.lr716Ranges
 state.mu.Lock()
 defer state.mu.Unlock()
 if m.cc.epoch.Load()!=m.epoch || m.s.auth.gen.Load()!=m.agen{return}
 if state.cache==nil{
  state.cache=new(clockShard[[]byte])
  state.cache.init(lr716Budget.Load())
 }
 if state.cache.getLocked(key)==nil{
  cp:=bytes.Clone(data)
  state.cache.insertLocked(key,cp,int64(len(cp))+128,state.cache.gen)
 }
}
func lr716SpanBytes(s *Store)int64{
 state:=&s.lr716Ranges
 state.mu.Lock()
 defer state.mu.Unlock()
 if state.cache==nil{return 0}
 return state.cache.bytes
}
func lr716CheckExpiry(s *Store)bool{
 state:=&s.lr716Ranges
 state.mu.Lock()
 if state.cache==nil||len(state.cache.m)==0||cacheRevalidateAfter<=0{state.mu.Unlock();return false}
 var key [32]byte
 for k,e:=range state.cache.m {
  key=k
  e.born=cacheNow()-int64(cacheRevalidateAfter)-1
  break
 }
 state.mu.Unlock()
 return lr716SpanGet(s,key)==nil
}

'''+s[b:]
s=s.replace('lr716SpanGet(key);out!=nil','lr716SpanGet(m.s,key);out!=nil')
assert 'lr716SpanReset' not in s
assert 'type chunkCache struct' in s and 'type RemoteOffloadReport struct' in s
p.write_text(s)
