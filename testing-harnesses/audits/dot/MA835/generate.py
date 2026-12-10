from pathlib import Path
p=Path("ma833/source/zeros3.go")
s=p.read_text()
i=s.index("func (p *repGTPack) Resolve()")
j=s.index("// Port source:",i)
a=s[i:j]
a=a.replace("var leaf []byte\n", """var leaf []byte
 var idHash hash.Hash
 var header [32]byte
 if ma835Mode&1 != 0 {
  idHash = p.Algo.New()
 }
""",1)
a=a.replace("e.ID = repGTObjectID(p.Algo, t, payload)", """if idHash == nil {
   e.ID = repGTObjectID(p.Algo, t, payload)
  } else {
   idHash.Reset()
   head := append(header[:0], t.String()...)
   head = append(head, ' ')
   head = strconv.AppendInt(head, int64(len(payload)), 10)
   head = append(head, 0)
   idHash.Write(head)
   idHash.Write(payload)
   e.ID = idHash.Sum(nil)
  }""",1)
a=a.replace("kids := append([]int(nil), ofsKids[i]...)", """kids := ofsKids[i]
  if ma835Mode&2 == 0 {
   kids = append([]int(nil), kids...)
  }""",1)
a=a.replace("kids = append(kids, w...)", """if ma835Mode&2 == 0 {
    kids = append(kids, w...)
   } else if len(kids) == 0 {
    kids = w
   } else {
    kids = append(kids[:len(kids):len(kids)], w...)
   }""",1)
assert a.count("ma835Mode&")==3
Path("ma835/src/zeros3.go").write_text(s[:i]+"var ma835Mode int\n\n"+a+s[j:])
