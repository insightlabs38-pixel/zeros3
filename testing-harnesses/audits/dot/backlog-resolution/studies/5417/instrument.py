from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='type bagHeads struct {\n\tl    []*bagReader\n\trows [][]byte\n}'
b='type bagHeads struct {\n\tl    []*bagReader\n\trows [][]byte\n compareCount5417 int64\n}'
assert s.count(a)==1;s=s.replace(a,b)
a='func (h *bagHeads) Less(i, j int) bool {\n\treturn bytes.Compare'
b='func (h *bagHeads) Less(i, j int) bool {\n h.compareCount5417++\n\treturn bytes.Compare'
assert s.count(a)==1;s=s.replace(a,b);p.write_text(s)
