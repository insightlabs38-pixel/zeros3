from pathlib import Path
import sys
a,b,old=map(Path,sys.argv[1:])
s=a.read_text()
q='func cdcScan(p []byte, hash, mask uint64) (int, uint64) {'
assert s.count(q)==1
s=s.replace(q,q.replace('cdcScan','ma3314StockScan'))
q='func (s *Store) ingestPipelinedTo(r io.Reader, withMD5 bool, opt ingestOptions, sink chunkSink) (ingestResult, error) {'
assert s.count(q)==1
s=s.replace(q,q+'\n    ma3314PipeStarts.Add(1)')
x=old.read_text()
i=x.index('func prefixGate(')
j=x.index('\nfunc eachKiB',i)
x=x[i:j].replace('prefixGate','ma3314Prefix').replace('cdcScan','ma3314StockScan')
s+='\nvar ma3314Trial atomic.Bool\nvar ma3314PipeStarts atomic.Int64\n'+x+'''
func cdcScan(p []byte,hash,mask uint64)(int,uint64){
    if ma3314Trial.Load(){return ma3314Prefix(p,hash,mask)}
    return ma3314StockScan(p,hash,mask)
}
'''
b.write_text(s)
