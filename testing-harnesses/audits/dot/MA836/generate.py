from pathlib import Path
s=Path("ma833/source/zeros3.go").read_text()
i=s.index("func (p *repGTPack) Resolve()")
j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("payload []byte, depth int) error", "payload []byte, depth int, borrowed bool) error",1)
a=a.replace("stack = append(stack, frame", """if borrowed {
   if ma836Count { ma836Promote++ }
   if ma836Mode == 2 && cap(payload)-len(payload) <= 8<<10 {
    if ma836Count { ma836Detach++ }
    leaf = nil
   } else {
    payload = bytes.Clone(payload)
   }
  }
  stack = append(stack, frame""",1)
a=a.replace("pl, 0); err", "pl, 0, false); err",1)
a=a.replace("if tgt <= 256<<10 && len(ofsKids[k]) == 0 && len(refWait) == 0 {", """borrow := tgt <= 256<<10 && len(ofsKids[k]) == 0 && (ma836Mode != 0 || len(refWait) == 0)
   if borrow {
    if ma836Count { ma836Borrow++ }""",1)
a=a.replace("out, p.Entries[f.idx].Depth+1); err", "out, p.Entries[f.idx].Depth+1, borrow); err",1)
assert a.count('ma836Mode')==2 and a.count('ma836Count')==3 and a.count('bytes.Clone')==1 and a.count('register(')==2 and ', borrow);' in a and ', false);' in a
Path("ma836/src/zeros3.go").write_text(s[:i]+"var ma836Mode, ma836Borrow, ma836Promote, ma836Detach int\nvar ma836Count bool\n\n"+a+s[j:])
