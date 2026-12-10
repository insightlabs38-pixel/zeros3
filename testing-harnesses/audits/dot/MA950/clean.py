from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('type repGTzreader struct {');b=s.index('// InflateTo streams',a)
r=s[a:b]
old='crc  uint32 // CRC-32 over the header bytes given to reset plus every consumed byte'
assert r.count(old)==1
r=r.replace(old,old+'\n copyScratch []byte // private, bounded reuse for the checked stream pump')
old='n, err := io.Copy(io.MultiWriter(sink, w), io.LimitReader(fr, want+1))'
assert r.count(old)==1
r=r.replace(old,'''size:=max(1,int(min(want+1,32<<10)))
 if cap(z.copyScratch)<size{z.copyScratch=make([]byte,size)}
 n,err:=io.CopyBuffer(io.MultiWriter(sink,w),io.LimitReader(fr,want+1),z.copyScratch[:size])''')
(p/'source/zeros3.go').write_text(s[:a]+r+s[b:])
