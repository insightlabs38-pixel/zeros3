from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func projectionEntryDigest(');j=s.index('func newProjectionRow(',i)
p=s[i:j]
x='buf := append([]byte("zeros3/projection/entry/v1\\x00"), boundary[:]...)'
assert p.count(x)==1
p=p.replace(x,'''const domain="zeros3/projection/entry/v1\\x00"
    var buf []byte
    // Avoid heap preimages only where the fixed scratch holds the
    // entire preimage; leave the existing long-key strategy intact.
    if len(key)<=256-len(domain)-len(boundary)-len(sum)-binary.MaxVarintLen64 {
        var small [256]byte
        buf=append(small[:0],domain...)
        buf=append(buf,boundary[:]...)
        buf=appendManifestString(buf,key)
        return sha256.Sum256(append(buf,sum[:]...))
    }
    buf=append([]byte(domain),boundary[:]...)''')
b.write_text(s[:i]+p+s[j:])
