#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
needle='func (s *Store) ListPartsPage('
i=s.index(needle)
j=s.index('// AbortMultipartUpload',i)
old=s[i:j]
paired='''var partsMode101 atomic.Int32
func (s *Store) ListPartsPage(bucket,key,uploadID string, marker, maximum int)(listPartsPage,error){
	switch partsMode101.Load(){
	case 1:return s.partsBitmap101(bucket,key,uploadID,marker,maximum,false)
	case 2:return s.partsBitmap101(bucket,key,uploadID,marker,maximum,true)
	case 3:return s.partsSnapshot101(bucket,key,uploadID,marker,maximum)
	default:return s.partsBase101(bucket,key,uploadID,marker,maximum)
	}
}
'''+old.replace(needle,'func (s *Store) partsBase101(',1)
s=s[:i]+paired+s[j:]
sys.stdout.write(s)
