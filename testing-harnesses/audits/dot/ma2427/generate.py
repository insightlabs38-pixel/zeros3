from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
pairs=[('listPartsResult','Part','ma2427PartsHeader'),('listMultipartUploadsResult','Upload','ma2427UploadsHeader')]
out='package main\nimport "encoding/xml"\n\n'
for shape,field,fn in pairs:
    prefix=f'func (r {shape}) appendXML(b []byte) []byte {{'
    a=s.index(prefix)
    b=s.index(f'\n\tfor _, ',a)
    assert ('range r.'+field) in s[b:s.index('\n',b+1)]
    out+=s[a:b].replace('appendXML',fn)+'\n\treturn b\n}\n\n'
Path(sys.argv[2]).write_text(out)
