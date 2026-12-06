#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in ('paired','selected')
old='reader.handles.data165 = &scratch'
assert s.count(old)==1
condition='len(parts)>1 || len(parts[0].chunks)>1'
if mode=='paired':
 condition='reader.handles.readMode103!=2 || '+condition
 s=s.replace('reader.handles.readMode103 = partMode102.Load()','reader.handles.readMode103 = partMode102.Load()',1)
 needle='		var src io.Reader = reader'
 assert s.count(needle)==1
 s=s.replace(needle,'		if reader.handles.readMode103==2{reader.handles.readMode103=1}\n'+needle,1)
sys.stdout.write(s.replace(old,'if '+condition+' {reader.handles.data165=&scratch}',1))
