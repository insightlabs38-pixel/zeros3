from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) provenMultipart(')
b=s.index('\n}\n',a)+3
old=s[a:b]
assert old.count('res.chunks = append(res.chunks, part.chunks...)')==1
new=old.replace('res := ingestResult{chunks: []chunkRef{}, objSHA256: sum}',
                'res := ingestResult{objSHA256: sum}\n\trefs := 0')
new=new.replace('res.chunks = append(res.chunks, part.chunks...)',
                'if len(part.chunks) > math.MaxInt-refs {\n\t\t\treturn ingestResult{}, false\n\t\t}\n\t\trefs += len(part.chunks)')
new=new.replace('\treturn res, true','\tres.chunks = make([]chunkRef, 0, refs)\n\tfor _, part := range parts {\n\t\tres.chunks = append(res.chunks, part.chunks...)\n\t}\n\treturn res, true')
assert new!=old
stock=old.replace('provenMultipart(', 'ma2423StockProvenMultipart(',1)
s=s[:a]+stock+'\n'+new+s[b:]
p.write_text(s)
