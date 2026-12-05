#!/usr/bin/env python3
# Split the native NRC decoder immediately after checked table setup. The
# inner bitstream path below is verbatim and remains the native control.
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index('func ncNumcoreNRCDecode(')
i=s.index('\trl, k := binary.Uvarint(payload[pos:])',a)
b=s.index('func ncNumcoreLE(',i)
inner=s[i:b]
s=s[:i]+'''	return l46NRCDecodeFlat(d,payload[pos:],pred,n,c,eb,flat)
}

func l46NRCDecodeFlat(d ncNumcoreDType,payload,pred []byte,n int,c ncNumcore_nrcCfg,eb int,flat [][ncNumcore_ransM]uint32)([]byte,error){
	w:=d.Width()
	pos:=0
'''+inner+s[b:]
Path(sys.argv[2]).write_text(s)
