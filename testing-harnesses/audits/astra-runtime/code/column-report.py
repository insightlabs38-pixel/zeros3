from pathlib import Path
import statistics,sys
print('input width baseCPU_nsB replayCPU_nsB cursorCPU_nsB replay/base cursor/base baseScratchB replayScratchB cursorScratchB')
for line in Path(sys.argv[1]).read_text().splitlines():
    v=dict(a.split('=',1) for a in line.split() if '=' in a)
    if 'file' in v:
        key=Path(v['file']).name
        width=v['width']
        arms=['base','replay','cursor']
        samples={k:[] for k in arms}
        scratch={}
    if 'arm' in v:
        k=v['arm']
        samples[k].append(float(v['cpuNSB']))
        assert scratch.setdefault(k,v['scratch'])==v['scratch']
        if all(len(b)==3 for b in samples.values()):
            a,b,c=[statistics.median(samples[k]) for k in arms]
            print(key,width,a,b,c,round(b/a,3),round(c/a,3),*(scratch[k] for k in arms))
