#!/usr/bin/env python3
import sys
from pathlib import Path
a=Path(sys.argv[1]).read_text()
a=a.replace('func manifestOrder100(s *Store, rows []listedObject) []location100 {','func manifestOrderReuse163(s *Store, rows []listedObject, out []location100) []location100 {',1)
a=a.replace('out:=make([]location100,len(rows))','out=slices.Grow(out[:0],len(rows))[:len(rows)]',1)
i=a.index('func manifestTimes100')
a=a[:i]+'''func manifestOrder100(s *Store, rows []listedObject) []location100 {
	return manifestOrderReuse163(s,rows,nil)
}
'''+a[i:]
sys.stdout.write(a)
