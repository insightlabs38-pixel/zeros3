#!/usr/bin/env python3
import sys
from pathlib import Path
base=Path(sys.argv[1]).read_text()
def repl(a,b):
 global base
 assert base.count(a)==1,a
 base=base.replace(a,b)
r=base.index('type nsGen struct {')
base=base[:r]+base[r:].replace('type nsGen struct {','type nsGen struct {\n fileBody159 int64',1)
repl('cache: cache, meta: *meta}', 'cache: cache, meta: *meta, fileBody159: body}')
repl('if err = s.nsAdopt(g, journal, verify); err == nil {',
'''if err = s.nsAdoptProof159(g,journal,func() error {
			parallel:=len(g.meta.Obj.Off)+len(g.meta.Hist.Off)>=8 && runtime.GOMAXPROCS(0)>1
			for _,p:=range [][]uint32{g.meta.Obj.Len,g.meta.Hist.Len}{
				for _,n:=range p{if n>1<<20{parallel=false;break}}
			}
			if !parallel {
				return scanGeneration159(g,g.f,g.fileBody159,64<<10,true)
			}
			return scanParallel159(g,g.f,g.fileBody159,64<<10,true)
		}); err == nil {''')
repl('g, verify, err := openNSGen(f, s.ns.cache)','g, _, err := openNSGen(f, s.ns.cache)')
repl('func (s *Store) nsAdopt(g *nsGen, journal journalReader, verify func() error) error {',
'''func (s *Store) nsAdopt(g *nsGen,journal journalReader,verify func() error) error {
	return s.nsAdoptProof159(g,journal,func()error{
		if e:=verify();e!=nil{return e}
		return g.check()
	})
}

// nsAdoptProof159 receives a complete file-and-page proof callback.
func (s *Store) nsAdoptProof159(g *nsGen, journal journalReader, verify func() error) error {''')
repl('''if fileErr = verify(); fileErr == nil {
			fileErr = g.check()
		}''','fileErr=verify()')
parts=[]
for name,start in (('fused_proof.go.fixture','func scanGeneration159('),
                   ('fused_pipeline.go.fixture','func scanParallel159('),
                   ('row.go','type pageScratch159 struct')):
 p=Path(sys.argv[2])/name
 s=p.read_text()
 parts.append(s[s.index(start):])
idx=base.index('func (g *nsGen) tables()')
sys.stdout.write(base[:idx]+'\n'.join(parts)+'\n'+base[idx:])
