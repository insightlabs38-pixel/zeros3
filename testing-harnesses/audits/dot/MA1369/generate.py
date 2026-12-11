from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1366/src/zeros3.go').read_text()
old='type packCompressor struct {'
assert s.count(old)==1
s=s.replace(old,'var ma1369KeepShortRaw atomic.Bool\n\n'+old+'\n ma1369Manifest func([32]byte)bool',1)
a='func (b *packBuilder) Add(sum [32]byte, data []byte) {'
s=s.replace(a,a+'''
 if b.comp!=nil&&b.comp.ma1369Manifest!=nil&&len(data)<=128&&b.comp.ma1369Manifest(sum){
   b.addEncoded(sum,len(data),data,packCodecRaw)
   return
 }
''',1)
i=s.index('func (s *Store) carryLivePacksOnce(')
a='comp := newBlockCompressor(enc.Compress, enc.BlockLog)'
j=s.index(a,i)+len(a)
s=s[:j]+'''
 if comp!=nil&&ma1369KeepShortRaw.Load(){comp.ma1369Manifest=live.hasManifest}
'''+s[j:]
(p/'src/zeros3.go').write_text(s)
