#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
lib=Path(sys.argv[2]).read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
i=s.index('type Store struct {')
j=s.index('\n}',i)
s=s[:j]+'\n\tpartBatch169 bool'+s[j:]
i=s.index('type rootCommitReq struct {')
j=s.index('\n}',i)
s=s[:j]+'\n\tpart169 *partCommit169'+s[j:]
i=s.index('func (s *Store) submitRootCommits(')
j=s.index('// Namespace transactions',i)
f=s[i:j]
a='''	for start := 0; start < len(batch); {'''
b=a+'''
		if first:=batch[start].part169;first!=nil{
			end:=start+1
			bytes:=journalGroupBegin+journalGroupFooter+journalHeaderSize+4+len(first.payload)
			for end<len(batch)&&end-start<partBatchRows169 {
				p:=batch[end].part169
				if p==nil||len(p.payload)+journalHeaderSize+4>partBatchBytes169-bytes{break}
				bytes+=len(p.payload)+journalHeaderSize+4
				end++
			}
			s.runPartBatch169(batch[start:end])
			start=end
			continue
		}'''
assert f.count(a)==1;f=f.replace(a,b,1)
a='for end < len(batch) && batch[end].serial == nil'
assert f.count(a)==1
f=f.replace(a,a+' && batch[end].part169 == nil',1)
s=s[:i]+f+s[j:]
i=s.index('func (s *Store) commitPart(')
j=s.index('func (s *Store) commitPartRecord(',i)
f=s[i:j]
a='''	err = s.submitSerialMutation(func() error {
		return s.commitPartRecord(bucket, key, uploadID, &multipartPart{
			partNumber: partNumber, size: ing.size, etag: etag, chunks: ing.chunks, pages: record.Pages,
			proof: ing.partProof, state: ing.partState, uploadedAt: uploadedAt,
		}, payload)
	})'''
b='''	part:=&multipartPart{
		partNumber: partNumber, size: ing.size, etag: etag, chunks: ing.chunks, pages: record.Pages,
		proof: ing.partProof, state: ing.partState, uploadedAt: uploadedAt,
	}
	if s.partBatch169&&s.journal.group!=nil&&len(payload)<=partBatchBytes169-journalGroupBegin-journalGroupFooter-journalHeaderSize-4 {
		r:=&rootCommitReq{part169:&partCommit169{bucket:bucket,key:key,upload:uploadID,part:part,payload:payload}}
		s.submitRootCommit(r)
		err=r.err
	}else{
		err=s.submitSerialMutation(func()error{return s.commitPartRecord(bucket,key,uploadID,part,payload)})
	}'''
assert f.count(a)==1
s=s[:i]+lib+f.replace(a,b,1)+s[j:]
sys.stdout.write(s)
