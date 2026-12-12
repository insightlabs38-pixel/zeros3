from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/'ma2325'/'generate.py'),str(p)],check=True)
s=p.read_text()
def repl(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
repl('var ma2325Borrow atomic.Bool','var ma2325Borrow atomic.Bool\nvar ma2326TwoChoices atomic.Bool')
repl('borrowSpans bool','borrowSpans bool\n twoSpanChoices bool')
repl('s.ccache.borrowSpans=spanBudget>0 && ma2325Borrow.Load()','s.ccache.borrowSpans=spanBudget>0 && ma2325Borrow.Load()\n s.ccache.twoSpanChoices=s.ccache.borrowSpans&&ma2326TwoChoices.Load()')
a=s.index(' if m.cc.borrowSpans {',s.index('func (m *manifestReader) getShortSpan('))
z=s.index(' sh:=&m.cc.spans',a)
s=s[:a]+''' if m.cc.borrowSpans {
  primary,secondary:=spanChoices(key)
  if hit:=m.getBorrowedSpan(key,primary);hit!=nil{return hit}
  if m.cc.twoSpanChoices{return m.getBorrowedSpan(key,secondary)}
  return nil
 }
'''+s[z:]
a=s.index(' if m.cc.borrowSpans {',s.index('func (m *manifestReader) putShortSpan('))
z=s.index(' sh:=&m.cc.spans',a)
block=s[a:z]
assert block.count('sh:=m.cc.shard(&key)')==1
block=block.replace('sh:=m.cc.shard(&key)','''idx,secondary:=spanChoices(key)
  if m.cc.twoSpanChoices {
   first,hit:=m.borrowedFree(key,idx)
   if hit{return}
   second,hit:=m.borrowedFree(key,secondary)
   if hit{return}
   if second>first{idx=secondary}
  }
  sh:=&m.cc.shards[idx]''')
block=block.replace('&m.cc.borrowed[key[0]&(chunkCacheShards-1)]','&m.cc.borrowed[idx]')
s=s[:a]+block+s[z:]
a=s.index('func (m *manifestReader) getShortSpan(')
s=s[:a]+'''func spanChoices(key [32]byte)(byte,byte) {
 primary:=key[0]&(chunkCacheShards-1)
 second:=(primary+1+key[1]%(chunkCacheShards-1))&(chunkCacheShards-1)
 return primary,second
}
func(m *manifestReader) getBorrowedSpan(key [32]byte,idx byte)[]byte {
 sh:=&m.cc.shards[idx]
 sh.mu.Lock()
 defer sh.mu.Unlock()
 if !m.shortSpanCurrent(){return nil}
 b:=&m.cc.borrowed[idx]
 e:=b.getLocked(key)
 if e==nil{return nil}
 if e.expired(){b.removeLocked(e);return nil}
 return e.val
}
func(m *manifestReader) borrowedFree(key [32]byte,idx byte)(int64,bool) {
 sh:=&m.cc.shards[idx]
 sh.mu.RLock()
 b:=&m.cc.borrowed[idx]
 e:=b.m[key]
 hit:=e!=nil&&!e.expired()
 free:=min(m.cc.spanBudget/chunkCacheShards,sh.cap-sh.bytes)-b.bytes
 sh.mu.RUnlock()
 return free,hit
}

'''+s[a:]
p.write_text(s)
