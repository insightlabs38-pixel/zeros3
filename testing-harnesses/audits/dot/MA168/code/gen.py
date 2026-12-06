#!/usr/bin/env python3
from pathlib import Path
import sys
base,lib=(Path(x).read_text() for x in sys.argv[1:3])
s=base
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
i=s.index('type Store struct {')
j=s.index('\n}',i)
s=s[:j]+'\n\twritePartRefs168 bool'+s[j:]
i=s.index('func encodeUploadPartPayload(')
s=s[:i]+lib+'\n'+s[i:]
edit('var p journalUploadPartPayload\n\t\tif err := json.Unmarshal(rec.payload, &p); err != nil {','var p journalUploadPartPayload\n\t\tif err := s.decodeUploadPart168(rec.payload, &p); err != nil {')
i=s.index('func (s *Store) journalRoots(');j=s.index('\n// ---- retirement set',i)
f=s[i:j]
a='''		} else if err := json.Unmarshal(rec.payload, &r); err != nil {'''
b='''		} else if rec.recType == recordTypeUploadPart && bytes.HasPrefix(rec.payload, []byte(partRefsMagic168)) {
			var p journalUploadPartPayload
			if err:=s.decodeUploadPart168(rec.payload,&p);err!=nil{return fmt.Errorf("journal frame %d: %w",rec.seq,err)}
			r=journalRoot{UploadID:p.UploadID,PartNumber:p.PartNumber,Size:p.Size,Pages:p.Pages,Chunks:p.Chunks}
		} else if err := json.Unmarshal(rec.payload, &r); err != nil {'''
assert f.count(a)==1;s=s[:i]+f.replace(a,b,1)+s[j:]
a='''	payload, err := encodeUploadPartPayload(record)
	if err != nil {
		return "", err
	}'''
b='\tvar payload []byte\n\tvar err error\n\tif s.writePartRefs168 {\n\t\tif enc,_,ok:=encodePart168(record,true);ok{\n\t\t\tif e:=s.ensureFeature(partRefsFeature168);e!=nil{return "",e}\n\t\t\tpayload=enc\n\t\t}\n\t}\n\tif payload==nil {\n\t\tpayload,err=encodeUploadPartPayload(record)\n\t\tif err!=nil{return "",err}\n\t}'
edit(a,b)
edit('x != journalPartPagesFeature && x != multipartAdoptFeature','x != journalPartPagesFeature && x != partRefsFeature168 && x != multipartAdoptFeature')
edit('x != journalGroupFeature && x != journalBinFeature\n','x != journalGroupFeature && x != journalBinFeature && x != partRefsFeature168\n')
sys.stdout.write(s)
