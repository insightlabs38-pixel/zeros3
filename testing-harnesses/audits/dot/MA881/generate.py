from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func repSSWalkBlock(");j=s.index("// Port source:",i);a=s[i:j]
sig="func repSSWalkBlock(b []byte, lim repSSLimits, fn func(i int, key, val []byte) error) (*repSSLayout, error) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return ma881Walk(b,lim,fn,0)
}
var ma881Mode atomic.Int32
var ma881Keyless atomic.Int64
var ma881Sharedless atomic.Int64

func ma881Walk(b []byte,lim repSSLimits,fn func(i int,key,val []byte)error,mode int32)(*repSSLayout,error) {
 keyless:=mode&1!=0 && fn==nil
 sharedless:=mode&2!=0 && fn==nil
 if keyless {ma881Keyless.Add(1)}
 if sharedless {ma881Sharedless.Add(1)}
""",1)
a=a.replace("var key []byte","var key []byte\n prevLen:=0",1)
old='''		if shared > uint64(len(key)) || (isRestart && shared != 0) {
			return nil, repSScorrupt("shared length %d with previous key of %d at %d", shared, len(key), pos)
		}'''
assert a.count(old)==1
a=a.replace(old,old.replace("len(key)","prevLen"),1)
old='''		key = append(key[:shared], b[hdr:hdr+int(nonShared)]...)
		val := b[hdr+int(nonShared) : hdr+int(nonShared)+int(vlen)]
		l.Shared = append(l.Shared, int(shared))'''
assert a.count(old)==1
a=a.replace(old,'''prevLen=int(shared)+int(nonShared)
  if !keyless {key=append(key[:shared],b[hdr:hdr+int(nonShared)]...)}
  val:=b[hdr+int(nonShared):hdr+int(nonShared)+int(vlen)]
  if !sharedless {l.Shared=append(l.Shared,int(shared))}''',1)
s=s[:i]+a+s[j:]
i=s.index("func repSSrestartInterval(");j=s.index("// Port source:",i);a=s[i:j]
old="lay, err := repSSWalkBlock(dec, lim, nil)"
assert a.count(old)==1
a=a.replace(old,"lay, err := ma881Walk(dec,lim,nil,ma881Mode.Load())")
s=s[:i]+a+s[j:]
Path("ma881/src/zeros3.go").write_text(s)
