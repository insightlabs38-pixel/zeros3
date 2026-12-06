#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
variant=sys.argv[3]
assert variant in ("parallel", "both")
def replace(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b,1)
a="func (s *Store) stagePackWithin(t tier, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, comp *packCompressor, stageBytes int64, checkpoint func() error, bodyHash *[32]byte) (string, []packEntry, error) {"
b=a.replace("stagePackWithin(","stagePackWithinH(").replace("skip func(compactCandidate","readWithHandle stageSourceReader, skip func(compactCandidate")
replace(a,"type stageSourceReader func([32]byte,*packHandles) ([]byte,error)\n\n"+a+'''
	return s.stagePackWithinH(t,batch,read,nil,skip,comp,stageBytes,checkpoint,bodyHash)
}

'''+b+('''
	// Dictionary selection and serial staging own this reader separately
	// from any asynchronous preparation workers.
	var sampleHandles packHandles
	if readWithHandle!=nil {
		read=func(sum [32]byte)([]byte,error){return readWithHandle(sum,&sampleHandles)}
		defer sampleHandles.close()
	}
''' if variant=="both" else ""))
old="if err := s.stageRecordsParallel(b, batch, read, skip, comp, workers, pause); err != nil {"
replace(old,("sampleHandles.close()\n\t\t" if variant=="both" else "")+"if err := s.stageRecordsParallelH(b, batch, read, readWithHandle, skip, comp, workers, pause); err != nil {")
replace("return s.stagePackWithin(t, batch, read, skip, comp, stageBytes, checkpoint, bodyHash)",
        "return s.stagePackWithinH(t, batch, read, readWithHandle, skip, comp, stageBytes, checkpoint, bodyHash)")
a="func (s *Store) stageRecordsParallel(b *packBuilder, batch []compactCandidate, read func([32]byte) ([]byte, error), skip func(compactCandidate, error) error, tmpl *packCompressor, workers int, pause func(int64) error) error {"
b=a.replace("stageRecordsParallel(","stageRecordsParallelH(").replace("skip func(compactCandidate","readWithHandle stageSourceReader, skip func(compactCandidate")
replace(a,a+'''
	return s.stageRecordsParallelH(b,batch,read,nil,skip,tmpl,workers,pause)
}

'''+b+'''
	type worker struct {
		comp *packCompressor
		handle *packHandles
	}
''')
i=s.index("func (s *Store) stageRecordsParallelH(")
j=s.index("\n// publishPack verifies",i)
x=s[i:j]
a0="parallelForState(hi-lo, workers, 1, func() *packCompressor {"
assert x.count(a0)==1
x=x.replace(a0,'''parallelForState(hi-lo, workers, 1, func() worker {
			var w worker
			if readWithHandle!=nil {w.handle=&packHandles{}}''')
x=x.replace("if tmpl == nil {\n\t\t\t\treturn nil","if tmpl == nil {\n\t\t\t\treturn w")
x=x.replace("return c\n\t\t}, func(c *packCompressor) {",'''w.comp=c
			return w
		}, func(w worker) {
			w.handle.close()
			c:=w.comp''')
a0="""}, func(comp *packCompressor, k int) {
			r := &out[k]
			data, err := read(batch[lo+k].sum)"""
assert x.count(a0)==1
x=x.replace(a0,'''}, func(w worker, k int) {
			r := &out[k]
			var data []byte
			var err error
			if w.handle!=nil {
				data,err=readWithHandle(batch[lo+k].sum,w.handle)
			}else{
				data,err=read(batch[lo+k].sum)
			}''')
x=x.replace("comp.encode(data)","w.comp.encode(data)")
s=s[:i]+x+s[j:]
a="func (s *Store) readRawCarryCandidate(sum [32]byte) ([]byte, error) {"
replace(a,a+'''
	return s.readRawCarryCandidateH(sum,nil)
}

func (s *Store) readRawCarryCandidateH(sum [32]byte,h *packHandles) ([]byte,error) {''')
replace("st.readPackedRecord(sum, loc, nil, nil, true)","st.readPackedRecord(sum, loc, h, nil, true)")
a="""	read := func(sum [32]byte) ([]byte, error) { return s.casReadExcluding(sum, nil) }
	if enc.verifiedRaw {
		read = s.readRawCarryCandidate
	}"""
replace(a,'''	read := func(sum [32]byte) ([]byte, error) { return s.casReadExcluding(sum, nil) }
	readWithHandle := func(sum [32]byte,h *packHandles)([]byte,error){return s.casReadH(sum,nil,h)}
	if enc.verifiedRaw {
		read = s.readRawCarryCandidate
		readWithHandle=s.readRawCarryCandidateH
	}''')
replace("s.stagePackWithin(pl.t, batch, read, abort, comp, stageRemaining, enc.checkpoint, &hash)",
        "s.stagePackWithinH(pl.t, batch, read, readWithHandle, abort, comp, stageRemaining, enc.checkpoint, &hash)")
Path(sys.argv[2]).write_text(s)
