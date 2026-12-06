#!/usr/bin/env python3
"""Instrument dispatcher stage boundaries without changing acknowledgments."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('type rootCommitReq struct {')
j=s.index('\n}',i)
s=s[:j]+'\n\ttrace107At time.Time\n\ttrace107Part bool'+s[j:]
i=s.index('func (s *Store) submitRootCommits(')
j=s.index('// Namespace transactions',i)
f=s[i:j]
def replace(a,b):
 global f
 assert f.count(a)==1,a
 f=f.replace(a,b,1)
replace('func (s *Store) submitRootCommits(','''var traceAck107 func(*rootCommitReq, time.Time, bool)

func stampAck107(reqs []*rootCommitReq) {
 if traceAck107==nil{return}
 now:=time.Now()
 for _,r:=range reqs{r.trace107At=now}
}

func (s *Store) submitRootCommits(''')
replace('for _, req := range batch {\n\t\t\tclose(req.done)\n\t\t}', '''if callback:=traceAck107;callback!=nil&&p==nil {
   now:=time.Now()
   for _,r:=range batch{callback(r,now,r==reqs[0])}
  }
  for _, req := range batch {
   close(req.done)
  }''')
replace('s.runPartBatch169(batch[start:end])','s.runPartBatch169(batch[start:end])\n   stampAck107(batch[start:end])')
replace('batch[start].err = run()','batch[start].err = run()\n   stampAck107(batch[start:start+1])')
replace('s.runRootCommits(batch[start:end])','s.runRootCommits(batch[start:end])\n  stampAck107(batch[start:end])')
s=s[:i]+f+s[j:]
i=s.index('func (s *Store) commitPart(')
j=s.index('func (s *Store) commitPartRecord(',i)
f=s[i:j]
replace('r := &rootCommitReq{part169:', 'r := &rootCommitReq{trace107Part:true,part169:')
replace('err = s.submitSerialMutation(func() error { return s.commitPartRecord(bucket, key, uploadID, part, payload) })','''r:= &rootCommitReq{trace107Part:true,serial:func()error{return s.commitPartRecord(bucket,key,uploadID,part,payload)}}
  s.submitRootCommit(r)
  err=r.err''')
sys.stdout.write(s[:i]+f+s[j:])
