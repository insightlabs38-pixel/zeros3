from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text()
a=base.index('func (s *Store) ListMultipartUploads(');b=base.index('// multipartETag',a)
stock=base[a:b].replace('func (s *Store) ListMultipartUploads(', 'func (s *Store) ma2417StockMultipartUploads(')
t=Path(sys.argv[2]).read_text()
i=t.index('func ma2408Uploads(');j=t.index('func TestMA2408UploadListExact(',i)
fixture=t[i:j].replace('ma2408','ma2417')
Path(sys.argv[3]).write_text('package main\nimport ("fmt";"strings";"sort")\n\n'+stock+fixture)
