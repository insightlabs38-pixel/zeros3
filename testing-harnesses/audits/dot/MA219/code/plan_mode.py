from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('var ma219LazyDiag, ma219LazyScratch bool','var ma219LazyDiag, ma219LazyScratch, ma219PlanScratch bool',1)
a='''	var uniqueBytes int64
	for _, c := range plan {
		uniqueBytes += int64(c.length)
	}'''
b='''	var uniqueBytes int64
	var ceiling uint32
	for _, c := range plan {
		uniqueBytes += int64(c.length)
		if ma219PlanScratch {
			ceiling = max(ceiling,c.length)
		}
	}'''
assert s.count(a)==2
s=s.replace(a,b)
a='if !ma219LazyScratch {'
assert s.count(a)==2
s=s.replace(a,'if !ma219LazyScratch && !ma219PlanScratch {')
a='''		if ma219LazyScratch {
			payload = ma219EnsureScratch(payload, int(stored))'''
b='''		if ma219PlanScratch {
			if payload == nil {payload=make([]byte,min(int(ceiling),cdcMaxChunkSize))}
			if codec != bundleCodecRaw && decoded == nil {decoded=make([]byte,min(int(ceiling),cdcMaxChunkSize))}
		} else if ma219LazyScratch {
			payload = ma219EnsureScratch(payload, int(stored))'''
assert s.count(a)==2
s=s.replace(a,b)
Path(sys.argv[2]).write_text(s)
