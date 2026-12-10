from pathlib import Path
s=Path("ma833/source/zeros3.go").read_text()
i=s.index("func repGitRebuildSeq(")
j=s.index("const maxGitTable",i)
a=s[i:j].replace("m := &repGTmreader{b: meta}","ma840Hits++\n m := &repGTmreader{b: meta}",1).replace("pi := 0","pi := 0\n var entryScratch [64]byte",1)
a=a.replace("baseEnc = repGTencodeOfs(nil, uint64(off-offs[i-d]))","""if ma840Mode&2 != 0 {
    var tmp [10]byte
    baseEnc = repGTencodeOfs(tmp[:0], uint64(off-offs[i-d]))
   } else {
    baseEnc = repGTencodeOfs(nil, uint64(off-offs[i-d]))
   }""",1)
a=a.replace("baseEnc = append([]byte(nil), m.take(a.Size())...)","""r := m.take(a.Size())
   if ma840Mode&2 != 0 {
    baseEnc = r
   } else {
    baseEnc = append([]byte(nil), r...)
   }""",1)
a=a.replace("z = append(z, b...)","""if ma840Mode&1 != 0 && len(ps)==1 {
     z=b
    } else {
     z=append(z,b...)
    }""",1)
a=a.replace("eh := repGTencodeEntryHeader(nil, kind, size)","""var eh []byte
  if ma840Mode&2 != 0 {eh=entryScratch[:0]}
  eh=repGTencodeEntryHeader(eh,kind,size)""",1)
assert a.count("ma840Mode&")==4
Path("ma840/src/zeros3.go").write_text(s[:i]+"var ma840Mode, ma840Hits int\n\n"+a+s[j:])
