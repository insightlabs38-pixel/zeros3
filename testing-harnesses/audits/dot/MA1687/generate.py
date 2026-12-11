from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1681/generate.py",str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) reachabilityScanOpts(');b=s.index('// Stage 3: merge in enumeration order.',a)
q=s[a:b]
o='''		parallelForState(len(visit), maintWorkers(), 64, func() *packHandles { return &packHandles{} }, (*packHandles).close,
			func(h *packHandles, k int) {
				i := visit[k]
				st := &steps[uniq[i]]
				verdicts[i] = s.analyzeManifest(st.uuid, st.sha, h)
			})'''
n='''		type scanWorker struct{
			h packHandles
			raw,decoded []byte
		}
		parallelForState(len(visit), maintWorkers(),64,func()*scanWorker{
			w:=&scanWorker{}
			if ma1687Trial{w.h.listRecordScratch=&w.raw;w.h.listDecodeScratch=&w.decoded}
			return w
		},func(w *scanWorker){w.h.close()},func(w *scanWorker,k int){
			i:=visit[k]
			st:=&steps[uniq[i]]
			// analyzeManifest retains owned digest/end slices, not the read payload.
			verdicts[i]=s.analyzeManifest(st.uuid,st.sha,&w.h)
		})'''
assert q.count(o)==1
s=s[:a]+'var ma1687Trial bool\n\n'+q.replace(o,n)+s[b:]
p.write_text(s)
