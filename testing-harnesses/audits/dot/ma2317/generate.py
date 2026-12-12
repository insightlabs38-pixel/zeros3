from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()

# Reserve part of the configured decoded-cache budget at open, only on stores
# whose durable format contains offloaded packs. Keep small caches untouched.
a=s.index('func openStoreLocked(');b=s.index('\n// CheckpointFallback',a);q=s[a:b]
mark='\tjournalPath := filepath.Join(root, "journal", "visibility.log")'
assert q.count(mark)==1 and q.count('newChunkCache(chunkCacheBytes())')==1
q=q.replace(mark,''' decodedBudget:=chunkCacheBytes()
 spanBudget:=int64(0)
 if decodedBudget>=2<<20 && slices.Contains(format.Features,remotePackFeature){
  spanBudget=256<<10
 }
'''+mark)
q=q.replace('newChunkCache(chunkCacheBytes())','newChunkCache(decodedBudget-spanBudget)').replace('\n\ts.space.floor = -1','\n s.ccache.spanBudget=spanBudget\n\ts.space.floor = -1',1)
s=s[:a]+q+s[b:]

mark='type chunkCache struct {'
assert s.count(mark)==1
s=s.replace(mark,'''type chunkCache struct {
 spanBudget int64
 spans clockShard[[]byte]''')

a=s.index('func (c *chunkCache) purge()');b=s.index('\ntype chunkCacheStats',a);q=s[a:b]
mark='\tc.epoch.Add(1)'
assert q.count(mark)==2
q=q.replace(mark,mark+'\n c.purgeSpans()')
s=s[:a]+q+s[b:]
a=s.index('func (m *manifestReader) span(');b=s.index('\n// primary is the packed record',a);q=s[a:b]
q=q.replace('if loc, ok := m.primary(sum, length); !ok || !m.pr.st.spanReadable(loc) {','loc,ok:=m.primary(sum,length)\n if !ok || !m.pr.st.spanReadable(loc) {')
a2=q.index('if _, ok := m.cc.get(&sum); ok || m.admit && m.cc.repeat(&sum) {'); b2=q.index('\n\tm.prefetchRemote',a2)
q=q[:a2]+'''if _,ok:=m.cc.get(&sum);ok{return nil,false}
 key,cacheSpan:=m.shortSpanKey(loc,sum,lo,hi)
 if cacheSpan {
  if out:=m.getShortSpan(key);out!=nil{return out,true}
 }
 if m.admit && m.cc.repeat(&sum){return nil,false}
'''+q[b2:]
q=q.replace('return data[lo-at : hi-at], true','out:=data[lo-at:hi-at]\n if cacheSpan{m.putShortSpan(key,out)}\n return out,true')
helper='''// shortSpanKey binds a verified range to its current store, physical pack,
// chunk, manifest, and serving generation. The cache belongs to the Store.
func (m *manifestReader) shortSpanKey(loc packLoc,sum [32]byte,lo,hi int64)([32]byte,bool){
 if !m.admit || m.cc.spanBudget==0 || hi-lo>4096 || 8*(hi-lo)>int64(loc.logical) || !isBlockedCodec(loc.codec){
  return [32]byte{},false
 }
 p:=m.pr.st.packs[loc.pack]
 if len(p.id)!=64 || remoteBodyAt(p.path)==nil || !m.shortSpanCurrent(){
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

func (m *manifestReader) shortSpanCurrent()bool{
 return m.cc.epoch.Load()==m.epoch && m.s.auth.gen.Load()==m.agen && !m.cc.retired.has(m.m.sha)
}

func (m *manifestReader) getShortSpan(key [32]byte)[]byte{
 sh:=&m.cc.spans
 sh.mu.Lock()
 defer sh.mu.Unlock()
 if !m.shortSpanCurrent(){return nil}
 e:=sh.getLocked(key)
 if e==nil{return nil}
 if e.expired(){sh.removeLocked(e);return nil}
 return e.val
}

func (m *manifestReader) putShortSpan(key [32]byte,data []byte){
 sh:=&m.cc.spans
 sh.mu.Lock()
 defer sh.mu.Unlock()
 if !m.shortSpanCurrent(){return}
 if sh.m==nil{sh.init(m.cc.spanBudget)}
 if sh.getLocked(key)==nil{
  cp:=bytes.Clone(data)
  sh.insertLocked(key,cp,int64(len(cp))+128,sh.gen)
 }
}

func (c *chunkCache) purgeSpans(){
 if c.spanBudget==0{return}
 sh:=&c.spans
 sh.mu.Lock()
 if sh.m!=nil{sh.purgeLocked()}
 sh.mu.Unlock()
}

'''
assert 'shortSpanKey' in q and 'putShortSpan' in q
p.write_text(s[:a]+helper+q+s[b:])
