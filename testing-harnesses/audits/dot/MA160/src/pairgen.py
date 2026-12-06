#!/usr/bin/env python3
import sys
from pathlib import Path
a,b=(Path(x).read_text() for x in sys.argv[1:3])
def ext(s,new):
 x=s.index('func journalBlockHashes(')
 y=s.index('\n// journalLastCRC',x)
 return s[x:y].replace('func journalBlockHashes(',f'func {new}(')
x=b.index('func journalBlockHashes(');y=b.index('\n// journalLastCRC',x)
w='''var warmProbeSized160 atomic.Bool
func journalBlockHashes(f io.ReaderAt,to int64,prior [][32]byte,priorTo int64)([][32]byte,error){
	if warmProbeSized160.Load(){return sizedProbe160(f,to,prior,priorTo)}
	return baseProbe160(f,to,prior,priorTo)
}
'''
sys.stdout.write(b[:x]+w+ext(a,'baseProbe160')+ext(b,'sizedProbe160')+b[y:])
