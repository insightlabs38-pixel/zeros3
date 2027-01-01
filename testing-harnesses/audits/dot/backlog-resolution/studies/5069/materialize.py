from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a));s=s.replace(a,b)
rep('err := s.recDiffTrees(prev, r.tree, &RecordsDiffResult{}, func(_ string, _, y []byte) error {\n\t\t\t\treturn s.recChunks(y, seen, func(c chunkSum, b []byte) { emit(recExChunk, c.sum, b) })','err := s.recDiffTrees(prev, r.tree, &RecordsDiffResult{}, func(_ string, old, y []byte) error {\n                if base==0 {old=nil} // self-contained full export retains exact wire\n                return s.recChunksDelta(y, old, seen, func(c chunkSum, b []byte) { emit(recExChunk, c.sum, b) })')
rep('func (s *Store) recChunks(raw []byte, seen map[[32]byte]bool, fn func(c chunkSum, b []byte)) error {\n','func (s *Store) recChunks(raw []byte, seen map[[32]byte]bool, fn func(c chunkSum, b []byte)) error {\n return s.recChunksDelta(raw,nil,seen,fn)\n}\n\n// The exact prior row is already exposed by the tree diff and the receiver holds\n// the prior committed root. Skip only hash-and-length-identical chunks in that row.\nfunc (s *Store) recChunksDelta(raw, prior []byte, seen map[[32]byte]bool, fn func(c chunkSum,b []byte)) error {\n')
a=s.index('func (s *Store) recChunksDelta(');b=s.index('// RecordsImportResult',a);x=s[a:b]
needle='\tfor _, c := range v.chunks {\n\t\tif seen[c.sum] {'
assert x.count(needle)==1
x=x.replace(needle,'''    var old recVal
    if len(prior)>0 && prior[0]==recFormChunked {
        old,err=recDecode(prior)
        if err!=nil{return err}
    }
    var known map[[32]byte]int64
    if len(old.chunks)>1 && len(v.chunks)>1 {
        known=make(map[[32]byte]int64,len(old.chunks))
        for _,c:=range old.chunks{known[c.sum]=c.n}
    }
    for _, c := range v.chunks {
        if seen[c.sum] {''')
needle='\t\tseen[c.sum] = true\n\t\tcb, err := s.casReadH(c.sum, nil, nil)'
assert x.count(needle)==1
x=x.replace(needle,'''        if known!=nil {
            if known[c.sum]==c.n {seen[c.sum]=true;continue}
        }else{
            found:=false
            for _,o:=range old.chunks{if o.sum==c.sum&&o.n==c.n{found=true;break}}
            if found{seen[c.sum]=true;continue}
        }
        seen[c.sum] = true
        cb, err := s.casReadH(c.sum, nil, nil)''')
s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
