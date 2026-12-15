from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func projectionEntryDigest('); j=s.index('func newProjectionRow(',i)
p=s[i:j]
x='buf := append([]byte("zeros3/projection/entry/v1\\x00"), boundary[:]...)'
assert p.count(x)==1
p=p.replace(x,'''const domain="zeros3/projection/entry/v1\\x00"
    if ma3962Mode==1{
      var small [256]byte
      buf:=append(small[:0],domain...)
      buf=append(buf,boundary[:]...)
      buf=appendManifestString(buf,key)
      return sha256.Sum256(append(buf,sum[:]...))
    }
    if ma3962Mode==2{
      h:=sha256.New()
      io.WriteString(h,domain)
      h.Write(boundary[:])
      var n [binary.MaxVarintLen64]byte
      h.Write(binary.AppendUvarint(n[:0],uint64(len(key))))
      io.WriteString(h,key)
      h.Write(sum[:])
      var out [32]byte
      h.Sum(out[:0])
      return out
    }
    '''+x)
b.write_text(s[:i]+p+s[j:])
