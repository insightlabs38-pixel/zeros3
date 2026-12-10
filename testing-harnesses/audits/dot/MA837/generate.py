from pathlib import Path
s=Path("ma833/source/zeros3.go").read_text()
i=s.index("func (b *repBuilder) encodeGit(src")
j=s.index("// A standalone idx",i)
a=s[i:j].replace('pairs := make(map[string][32]byte, len(pack.Entries))', '''var pairs map[string][32]byte
 var small []byte
 if ma837Mode&2 == 0 {
  pairs = make(map[string][32]byte, len(pack.Entries))
 }''',1)
a=a.replace('id, err := b.putStream(io.NewSectionReader(input, e.ZOff, e.ZEnd-e.ZOff), e.ZEnd-e.ZOff)', '''var id [32]byte
  var err error
  n := e.ZEnd-e.ZOff
  section := io.NewSectionReader(input, e.ZOff, n)
  if ma837Mode&1 != 0 && n > 0 && n <= min(repDirectMax, 64<<10) {
   if cap(small)<int(n) { small = make([]byte,0,int(n)) }
   part := small[:n]
   if _, err = io.ReadFull(section,part); err == nil {
    id,err = b.putBlob(part)
   }
  } else {
   id,err = b.putStream(section,n)
  }''',1)
a=a.replace('pairs[string(e.ID)] = id', 'if pairs != nil { pairs[string(e.ID)] = id }',1)
a=a.replace('index, count, err := repBuildIndex(pack.Algo.Size(), pairs)', '''var index []byte
 var count int64
 if pairs != nil {
  index,count,err = repBuildIndex(pack.Algo.Size(), pairs)
 } else {
  index,count,err = ma837PackIndex(pack.Algo.Size(), pack.Entries, entries)
 }''',1)
assert a.count('ma837Mode&')==2 and a.count('b.putStream(section,n)')==1
a+='''
// Build an exact native output index directly from already-resolved, aligned entries.
func ma837PackIndex(w int, named []repGTEntry, parts []gitEntry) ([]byte,int64,error) {
 if len(named)!=len(parts) {return nil,0,repCorrupt("Git index entry count")}
 order:=make([]int,len(named))
 for i:=range named {
  if len(named[i].ID)!=w {return nil,0,repCorrupt("Git index key width")}
  order[i]=i
 }
 slices.SortFunc(order,func(i,j int)int{return bytes.Compare(named[i].ID,named[j].ID)})
 out:=make([]byte,0,len(order)*(w+32))
 for j,i:=range order {
  if j>0 && bytes.Equal(named[i].ID,named[order[j-1]].ID){return nil,0,repCorrupt("Git index duplicate key")}
  out=append(out,named[i].ID...)
  out=append(out,parts[i].sha[:]...)
 }
 return out,int64(len(order)),nil
}

'''
Path("ma837/src/zeros3.go").write_text(s[:i]+"var ma837Mode int\n\n"+a+s[j:])
