from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2258/generate.py',str(p)],check=True)
s=p.read_text()
old='''		raw := s.newAuthObjAt(man)
		reader := &authSimilaritySketchReader{src: raw, hash: sha256.New()}
		features, err := authSketchAt(reader, man.TotalLength, 16)
		raw.close()'''
assert s.count(old)==1
s=s.replace(old,'''        raw, closeReader:=ma2263Source(s,man)
        reader:=&authSimilaritySketchReader{src:raw,hash:sha256.New()}
        features,err:=authSketchAt(reader,man.TotalLength,16)
        closeReader()''')
helper='''var ma2263Mode atomic.Int32
var ma2263StreamOpen atomic.Int64

func ma2263Source(s *Store,man manifestV1)(io.ReaderAt,func()){
 mode:=ma2263Mode.Load()
 if mode==1||mode==2{
  r:=s.newManifestReaderAt(man)
  if mode==2{r.lastEnd=0}
  return r,r.close
 }
 r:=s.newAuthObjAt(man)
 return r,r.close
}

'''
marker='type authSimilaritySketchReader struct {'
assert s.count(marker)==1;s=s.replace(marker,helper+marker)
old='m.rd = m.s.openServedReader(m.sm, byteRange{start: off, end: end})'
assert s.count(old)==1;s=s.replace(old,'ma2263StreamOpen.Add(1)\n'+old)
p.write_text(s)
