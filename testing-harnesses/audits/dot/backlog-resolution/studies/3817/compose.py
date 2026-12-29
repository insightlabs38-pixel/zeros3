"""Compose only the exact independent checked decoder semantics as test reference."""
import hashlib,pathlib,sys
w=pathlib.Path(sys.argv[1]);a=(w/'old.go').read_bytes();b=(w/'xz/zeros3.go').read_bytes();p=w/'transport/zeros3.go';c=p.read_bytes()
key=b'// Checked single-stream XZ with default-property'
ia=a.index(key);ib=b.index(key);assert a[:ia]==b[:ib]
if (w/'final/zeros3.go').exists():
    f=(w/'final/zeros3.go').read_bytes();ic=f.index(key);assert b[ib:]==f[ic:]
old=a[ia:];new=b[ib:];assert c.count(old)==1 and c.count(b'func (s *Store) VolumeImportNixTransport(')==1
c=c.replace(old,new,1)
a=b'DecodeXZSingleStream(ctx, section, n.FileSize, n.NarSize, n.FileSize, patchMaxDict, hex.EncodeToString(n.NarHash[:]), &sink)'
b=b'DecodeXZConcatenated(ctx, section, n.FileSize, n.NarSize, n.FileSize, patchMaxDict, 4096, hex.EncodeToString(n.NarHash[:]), &sink)'
assert c.count(a)==1
p.write_bytes(c.replace(a,b,1));print('test-only composed engine',hashlib.sha256(p.read_bytes()).hexdigest())
