"""Nonmutating counters on the actual CLR route consumers."""
from pathlib import Path
import sys
i,o=map(Path,sys.argv[1:])
s=i.read_text()
for a,b in [
 ("func repCLDecodeCoded(c int, v uint32) (table int, row uint32, ok bool) {","func repCLDecodeCoded(c int, v uint32) (table int, row uint32, ok bool) {\n if hook120Decode!=nil {hook120Decode(c,v)}"),
 ("func repCLEncodeCoded(c, table int, row uint32) (uint32, bool) {","func repCLEncodeCoded(c, table int, row uint32) (uint32, bool) {\n if hook120Encode!=nil {hook120Encode(c,table,row)}"),
 ("func repCLSetTables(s uint8) []int {","func repCLSetTables(s uint8) []int {\n if hook120Set!=nil {hook120Set(s)}"),
 ("\tf.TabEnd = pos\n\treturn nil","\tf.TabEnd = pos\n if hook120Layout!=nil {hook120Layout(f)}\n\treturn nil"),
]:
    if s.count(a)!=1:raise ValueError((a,s.count(a)))
    s=s.replace(a,b)
o.write_text(s)
