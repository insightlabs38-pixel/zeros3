from pathlib import Path
s=Path("ma833/source/zeros3.go").read_text()
i=s.index("func (p *repGTPack) Resolve()")
j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("payload []byte, depth int) error", "payload []byte, depth int, private bool) error",1)
a=a.replace("stack = append(stack, frame", """// A REF child is discovered by exact object identity, after hashing.
  // A private scratch view can become its base only as an owned copy.
  if private { payload = bytes.Clone(payload) }
  stack = append(stack, frame""",1)
a=a.replace("pl, 0); err", "pl, 0, false); err",1)
i2=a.index("// Registration hashes every output.")
j2=a.index("out, err = repGTApplyDeltaInto",i2)
a=a[:i2]+"""// Structural OFS parents always own their payload. REF parents
   // gain ownership only if registration finds actual waiting children.
   var out []byte
   private := tgt <= 256<<10 && len(ofsKids[k]) == 0
   if private {
    """+a[j2:]
a=a.replace("out, p.Entries[f.idx].Depth+1); err", "out, p.Entries[f.idx].Depth+1, private); err",1)
assert a.count("bytes.Clone(payload)")==1 and a.count("private")==6 and a.count("register(")==2
Path("ma838/source/zeros3.go").write_text(s[:i]+a+s[j:])
