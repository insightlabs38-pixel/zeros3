from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='type packCompressor struct {'
assert s.count(needle)==1
s=s.replace(needle,needle+'\n ma2301Remainder []byte')
a=s.index('func (s *Store) stageRecordsParallel(');b=s.index('\n// publishPack verifies',a);q=s[a:b]
q=q.replace('out := make([]stagedRecord, hi-lo)','''out := make([]stagedRecord, hi-lo)
  slab:=0
  if tmpl!=nil && tmpl.preset {
   switch ma2301Mode.Load(){case 1: slab=1024;case 2: slab=2048}
  }''')
q=q.replace('stageCompressors.Put(c)','c.ma2301Remainder=nil\n    stageCompressors.Put(c)')
needle='payload = bytes.Clone(payload) // the encoder reuses its buffer'
assert q.count(needle)==1
q=q.replace(needle,'''if slab!=0 && codec==packCodecPreset && len(payload)<=512{
     if len(comp.ma2301Remainder)<len(payload){
      comp.ma2301Remainder=make([]byte,slab)
      ma2301Slabs.Add(1)
     }
     dest:=comp.ma2301Remainder[:len(payload):len(payload)]
     comp.ma2301Remainder=comp.ma2301Remainder[len(payload):]
     copy(dest,payload)
     payload=dest
    }else{payload=bytes.Clone(payload)} // encoder reuses its buffer''')
p.write_text(s[:a]+'var ma2301Mode atomic.Int32\nvar ma2301Slabs atomic.Int64\n'+q+s[b:])
