#!/usr/bin/env python3
import sys
from pathlib import Path
a,b=(Path(x).read_text() for x in sys.argv[1:3])
def ext(s,new):
 i=s.index('func checkPageRows159(')
 j=s.index('\nfunc (g *nsGen) tables()',i)
 return s[i:j].replace('func checkPageRows159(',f'func {new}(')
i=b.index('func checkPageRows159(');j=b.index('\nfunc (g *nsGen) tables()',i)
w='''var rowsMode161 atomic.Bool
func checkPageRows159(b,first,next []byte,hist bool,strs []string,s *pageScratch159,buckets map[string]int)(int,error){
 if rowsMode161.Load(){return rowsNew161(b,first,next,hist,strs,s,buckets)}
 return rowsOld161(b,first,next,hist,strs,s,buckets)
}
'''
sys.stdout.write(b[:i]+w+ext(a,'rowsOld161')+ext(b,'rowsNew161')+b[j:])
