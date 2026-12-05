from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
a=a.replace('import (','import (\n\t"bytes"\n\t"slices"',1)
assert 'files: map[[32]byte]bool{}, ' in a
a=a.replace('files: map[[32]byte]bool{}, ','')
assert 'a.files[k] = true' in a
a=a.replace('a.files[k] = true','a.files = append(a.files, k)')
old='\treturn a, res'
assert a.count(old)==1
a=a.replace(old,'\tslices.SortFunc(a.files,func(a,b [32]byte)int{return bytes.Compare(a[:],b[:])})\n'+old)
Path(sys.argv[2]).write_text(a)
