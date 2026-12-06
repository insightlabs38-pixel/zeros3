#!/usr/bin/env python3
"""Independent optional group-slice notification, without journal changes."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
def field(typ, fields):
 global s
 i=s.index('type '+typ+' struct {')
 j=s.index('\n}',i)
 s=s[:j]+fields+s[j:]
field('Store','\n\treleaseSlice170 uint8')
field('rootCommitReq','\n\tmayNotify170 bool\n\tnotified170 bool')
i=s.index('func (s *Store) submitRootCommits(')
j=s.index('// Namespace transactions',i)
f=s[i:j]
def edit(a,b):
 global f
 assert f.count(a)==1,a
 f=f.replace(a,b,1)
edit('r := reqs[0]', '''r := reqs[0]
 mode170:=s.releaseSlice170
 // Compound requests depend on all their rows being done together.
 // Serial operations, including terminal transitions, remain conservative.
 if mode170 != 0 && len(reqs) == 1 && r.serial == nil && (mode170 == 2 || r.part169 != nil) {
  r.mayNotify170=true
 }''')
edit('for _, req := range batch {\n\t\t\t\treq.err = err\n\t\t\t}', '''for _,req:= range batch {
    if !req.notified170 {req.err=err}
   }''')
edit('for _, req := range batch {\n\t\t\tclose(req.done)\n\t\t}', '''for _,req:= range batch {
   if !req.notified170 {close(req.done)}
  }''')
edit('for start := 0; start < len(batch); {', '''// The attached caller still owns dispatch and returns at the end.
 notify170:=func(slice []*rootCommitReq){
  for _,req:=range slice{
   if req==r||!req.mayNotify170||req.err!=nil{continue}
   req.notified170=true
   close(req.done)
  }
 }
 for start := 0; start < len(batch); {''')
edit('s.runPartBatch169(batch[start:end])','s.runPartBatch169(batch[start:end])\n   if mode170!=0 && end<len(batch){notify170(batch[start:end])}')
edit('s.runRootCommits(batch[start:end])','s.runRootCommits(batch[start:end])\n  if mode170==2 && end<len(batch){notify170(batch[start:end])}')
sys.stdout.write(s[:i]+f+s[j:])
