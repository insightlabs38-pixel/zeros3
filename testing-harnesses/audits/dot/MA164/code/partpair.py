#!/usr/bin/env python3
from pathlib import Path
import sys
base,new=(Path(x).read_text() for x in sys.argv[1:3])
i='func (s *Store) ListPartsPage('
a=base.index(i); b=base.index('// AbortMultipartUpload',a)
old=base[a:b].replace(i,'func (s *Store) baseParts164(',1)
new=new.replace(i,'func (s *Store) trialParts164(',1)
new=new.replace('len(parts) >= 1024 && k <= 48','len(parts) >= 1024 && k <= 48 && partsMode101.Load()==2',1)
wrap='''var partsMode101 atomic.Int32
func (s *Store) ListPartsPage(bucket,key,uploadID string,marker,maxParts int)(listPartsPage,error){
 mode:=partsMode101.Load()
 if mode==0{return s.baseParts164(bucket,key,uploadID,marker,maxParts)}
 return s.trialParts164(bucket,key,uploadID,marker,maxParts)
}
'''
sys.stdout.write(new+wrap+old)
