from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='// matches reports that the root represents the manifest\'s object.'
assert s.count(p)==1
s=s.replace(p,'''var ma3417StackHex atomic.Bool

func ma3417LowerHexEqual(sum [32]byte,text string) bool{
    var scratch [2*sha256.Size]byte
    hex.Encode(scratch[:],sum[:])
    return string(scratch[:])==text
}

func ma3417IdentityMatches(sum [32]byte,text string) bool{
    if ma3417StackHex.Load(){return ma3417LowerHexEqual(sum,text)}
    return hex.EncodeToString(sum[:])==text
}

'''+p)
p='hex.EncodeToString(r.obj[:]) == v.objSHA && r.size == v.total'
p2='hex.EncodeToString(root.ObjSHA[:]) != man.ObjectSHA256 || root.ObjSize != man.TotalLength'
assert s.count(p)==1 and s.count(p2)>=1
i=s.index('func (rc *repReachCtx) closureOf')
j=s.index('func (s *Store) repClosureOf',i)
v=s[i:j];assert v.count(p2)==1
s=s[:i]+v.replace(p2,'!ma3417IdentityMatches(root.ObjSHA,man.ObjectSHA256) || root.ObjSize != man.TotalLength')+s[j:]
b.write_text(s.replace(p,'ma3417IdentityMatches(r.obj,v.objSHA) && r.size == v.total'))
