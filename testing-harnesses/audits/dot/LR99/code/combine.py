#!/usr/bin/env python3
import sys
from pathlib import Path
base,order,carry=(Path(x).read_text() for x in sys.argv[1:4])
def get(s,func):
 i=s.index(f'func {func}(')
 j=s.index('\n}',i)+2
 return s[i:j]
old=get(base,'checkPageRows159')
helper=get(order,'rowOrdered99')
new=old.replace('checkPageRows159(', 'rowsBase99(',1)
new+='\n'+helper
for s,n in ((order,'Order'),(carry,'Carry')):
 new+='\n'+get(s,'checkPageRows159').replace('checkPageRows159(',f'rows{n}99(',1)
new+='''
var mode99 atomic.Int32
func checkPageRows159(b,first,next []byte,hist bool,strs []string,s *pageScratch159,buckets map[string]int)(int,error){
 switch mode99.Load(){
 case 1: return rowsOrder99(b,first,next,hist,strs,s,buckets)
 case 2: return rowsCarry99(b,first,next,hist,strs,s,buckets)
 default: return rowsBase99(b,first,next,hist,strs,s,buckets)
 }
}
'''
sys.stdout.write(base.replace(old,new,1))
