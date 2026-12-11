from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1366/src/zeros3.go').read_text()
old='type packCompressor struct {'
assert s.count(old)==1
s=s.replace(old,'var ma1372KeepShortRaw atomic.Bool\n\n'+old+'\n ma1372Manifest func([32]byte)bool',1)
a='func (b *packBuilder) Add(sum [32]byte, data []byte) {'
s=s.replace(a,a+'''
 if b.comp!=nil&&b.comp.ma1372Manifest!=nil&&len(data)<=128&&b.comp.ma1372Manifest(sum){
   b.addEncoded(sum,len(data),data,packCodecRaw)
   return
 }
''',1)
i=s.index('func (s *Store) carryLivePacksOnce(')
a='comp := newBlockCompressor(enc.Compress, enc.BlockLog)'
j=s.index(a,i)+len(a)
s=s[:j]+'''
 if comp!=nil&&ma1372KeepShortRaw.Load(){comp.ma1372Manifest=live.hasManifest}
'''+s[j:]
i=s.index('func (s *Store) stageRecordsParallel(')
a='''r.logical = len(r.data)
			payload, codec := comp.encode(r.data)'''
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''r.logical = len(r.data)
            if tmpl!=nil&&tmpl.ma1372Manifest!=nil&&r.logical<=128&&tmpl.ma1372Manifest(batch[lo+k].sum){
               r.payload,r.codec=r.data,packCodecRaw
               return
            }
            payload, codec := comp.encode(r.data)''',1)
(p/'src/zeros3.go').write_text(s)
