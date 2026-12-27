from pathlib import Path
import difflib,subprocess
d=Path(__file__).parent;s=Path('/tmp/zs-base215/zeros3.go').read_text()
a=s.index('func (st *packState) remoteSpanRange(');b=s.index('// readRemoteSpan is',a)
old=s[a:b]
helper='''// packBlockStoredRange validates the complete restart table but retains only the
// selected physical interval. Planning is a hint; the decoder still performs
// its independent full table and payload digest verification.
func packBlockStoredRange(codec byte,stored []byte,storedLen int,logical uint32,lo,hi int64)(int64,int64,bool){
 if len(stored)<packBlockHeader||lo<0||hi<=lo||hi>int64(logical){return 0,0,false}
 log,c:=stored[0],stored[1]
 n:=int(binary.LittleEndian.Uint16(stored[2:4]))
 coder,minBlocks:=packCoderDeflate,2
 if codec==packCodecNative{coder,minBlocks=packCoderLZRC,1}else if codec!=packCodecBlocked{return 0,0,false}
 if log<packBlockMinLog||log>packBlockMaxLog||c!=coder||n<minBlocks||n!=(int(logical)+(1<<log)-1)>>log{return 0,0,false}
 tbl:=packBlockHeader+n*packBlockEntry
 if len(stored)<tbl{return 0,0,false}
 first,last:=int(lo>>log),int((hi-1)>>log)
 off:=tbl
 var start,end int
 for i:=range n{
  l:=binary.LittleEndian.Uint32(stored[packBlockHeader+i*packBlockEntry:])
  a,z:=i<<log,min(int(logical),(i+1)<<log)
  k:=int(l&^packBlockRaw)
  if l&packBlockRaw!=0&&k!=z-a||l&packBlockRaw==0&&(k==0||k>=z-a){return 0,0,false}
  if i==first{start=off};off+=k;if i==last{end=off}
 }
 if off!=storedLen{return 0,0,false}
 return int64(start),int64(end),true
}

'''
x='''blk, err := parsePackBlocksCodec(loc.codec, e.data, int(loc.stored), loc.logical)
		if err != nil {
			return 0, 0, false
		}
		first, last := int(lo>>blk.log), int((hi-1)>>blk.log)
		return o + int64(blk.offs[first]), o + int64(blk.offs[last]) + int64(blk.lens[last]&^packBlockRaw), true'''
assert old.count(x)==1
new=old.replace(x,'''a,z,ok:=packBlockStoredRange(loc.codec,e.data,int(loc.stored),loc.logical,lo,hi)
 if !ok{return 0,0,false};return o+a,o+z,true''',1)
p=s[:a]+helper+new+s[b:]
p=subprocess.run(['gofmt'],input=p,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),p.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
(d/'stock-oracle.txt').write_text(old.replace('func (st *packState) remoteSpanRange(', 'func (st *packState) remoteSpanRangeStock2046(',1))
