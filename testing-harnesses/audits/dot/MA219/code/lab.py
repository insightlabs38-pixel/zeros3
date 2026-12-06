from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func bundleReadFull(')
j=s.index('func mib(',i)
pre,a,b=s[:i],s[i:j],s[j:]
k=b.index('func readDeltaBundleWithBase(')
t=b.index('\nfunc ',k+5)
# t locates following function, not a lambda or body.
b,d,end=b[:k],b[k:t],b[t:]
x='func bundleReadFull('
assert a.count(x)==1
a=a.replace(x,'''var ma219LazyDiag, ma219LazyScratch bool
var ma219ReadBuffer = 1<<20

func ma219ChunkRead(r io.Reader, p []byte, sum [32]byte) error {
	if !ma219LazyDiag { return bundleReadFull(r,p,fmt.Sprintf("chunk %x payload",sum)) }
	if _,e:=io.ReadFull(r,p); e!=nil {
		if e==io.EOF || e==io.ErrUnexpectedEOF { return bundleErr("truncated chunk %x payload",sum) }
		return e
	}
	return nil
}

func ma219EnsureScratch(b []byte,n int) []byte {
	if cap(b)>=n {return b[:n]}
	return make([]byte,n,min(cdcMaxChunkSize,max(n,max(4096,cap(b)*2))))
}

func bundleReadFull(''',1)
def alter(part):
    for x,y in [
        ('bufio.NewReaderSize(r, 1<<20)','bufio.NewReaderSize(r, ma219ReadBuffer)'),
        ('payload := make([]byte, cdcMaxChunkSize)\n\tdecoded := make([]byte, cdcMaxChunkSize)',
         'var payload, decoded []byte\n\tif !ma219LazyScratch {payload=make([]byte, cdcMaxChunkSize); decoded=make([]byte, cdcMaxChunkSize)}'),
        ('if err := bundleReadFull(hr, payload[:stored], fmt.Sprintf("chunk %x payload", sum)); err != nil {',
         'if ma219LazyScratch {\n\t\t\tpayload = ma219EnsureScratch(payload,int(stored))\n\t\t\tif codec != bundleCodecRaw {decoded=ma219EnsureScratch(decoded,int(logical))}\n\t\t}\n\t\tif err := ma219ChunkRead(hr, payload[:stored],sum); err != nil {'),
    ]:
        assert part.count(x)==1,(x,part.count(x))
        part=part.replace(x,y,1)
    return part
assert a.count('func readBundle(')==1
a0,a1=a.split('func readBundle(',1)
a1=alter(a1)
d=alter(d)
Path(sys.argv[2]).write_text(pre+a0+'func readBundle('+a1+b+d+end)
