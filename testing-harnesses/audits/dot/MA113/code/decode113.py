from pathlib import Path
import sys
src,mode,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func repCLDecodeFrom('); z=s.index('\n// Port source:',a)
p=s[a:z]
def edit(old,new):
 global p
 if p.count(old)!=1:raise ValueError((mode,p.count(old),old[:80]))
 p=p.replace(old,new)
if mode in ('streams','all','full'):
 edit('''	for k, n := range expectedStreams {
		in[k] = make([]byte, 0, n)
	}''',''' // Both the output and the ephemeral reference lanes are bounded, but
 // keep their backing storage separate: a cached result must not pin the lanes.
 totalRefs:=0
 for _,n:=range expectedStreams{totalRefs+=n}
 refScratch:=make([]byte,totalRefs)
 refPos:=0
 for k,n:=range expectedStreams{
  in[k]=refScratch[refPos:refPos:refPos+n]
  refPos+=n
 }''')
if mode in ('capacity','full','preferred'):
 edit('	var ls []repCLlent\n',''' layoutCount:=len(c.Blobs)+1
 for _,s:=range slots {
  if s.Sp==repCLSpLayout || (s.Self>=0&&s.Sp==repCLSpRow){layoutCount++}
 }
 ls:=make([]repCLlent,0,layoutCount)
''')
if mode in ('layout','all','full','preferred'):
 edit('''	for i, e := range c.Blobs {
		ls = append(ls, repCLlent{f.Blob.Off + int64(e.Off), 2, i})
	}
	ls = append(ls, repCLlent{f.Str.Off, 3, 0})
	repCLsortLents(ls)''',''' tableEnd:=len(ls)
 for i,e:=range c.Blobs{
  ls=append(ls,repCLlent{f.Blob.Off+int64(e.Off),2,i})
 }
 ls=append(ls,repCLlent{f.Str.Off,3,0})
 repCLsortLayoutSections(ls,tableEnd)''')
if mode in ('values','all','full'):
 edit('\tlv := make([]uint64, len(ls))\n','')
 edit('\t\tlv[i] = v\n','')
 edit('''	var prevA, curA, prevFR, prevRes int64
	for i, e := range ls {
		v := lv[i]
		switch e.kind {
		case 3:
			continue''',''' var prevA,curA,prevFR,prevRes int64
 // The complete stream was validated before any semantic writes. Read its
 // values again, retaining only method RVA codes needed after the other fields.
 replay:=in[repCLStL]
 rvas:=make([]uint64,0,int(f.Tables[repCLTMethodDef].Rows))
 for _,e:=range ls{
  v,w:=binary.Uvarint(replay)
  replay=replay[w:]
  switch e.kind{
  case 3:
   for k:=uint64(0);k<v;k++{_,n:=binary.Uvarint(replay);replay=replay[n:]}
   continue''')
 edit('''			case repCLLRVA:
				continue // restored below, in row order, with the body layout''','''            case repCLLRVA:
                rvas=append(rvas,v)
                continue // restored below, in row order, with the body layout''')
 edit('''	prevEnd := f.CLIOff + 72
	for i, e := range ls {''',''' prevEnd:=f.CLIOff+72
 rvaIndex:=0
 for _,e:=range ls {''')
 edit('''		code := lv[i]''','''        code:=rvas[rvaIndex]
        rvaIndex++''')
s=s[:a]+p+s[z:]
if mode in ('layout','all','full','preferred'):
 i=s.index('func repCLsortLents(')
 s=s[:i]+'''// repCLsortLayoutSections preserves stable ties while taking the common
// case where the table and blob runs do not interleave and only the final
// #Strings marker has to be inserted. Other layouts use the existing sorter.
func repCLsortLayoutSections(a []repCLlent,tables int) {
 n:=len(a)-1
 if n<=0{return}
 left,right:=a[:tables],a[tables:n]
 ordered:=func(x []repCLlent)bool{
  for j:=1;j<len(x);j++{if x[j].off<x[j-1].off{return false}}
  return true
 }
 if !ordered(left)||!ordered(right){repCLsortLents(a);return}
 if len(left)>0&&len(right)>0&&left[len(left)-1].off>right[0].off{
  if right[len(right)-1].off>=left[0].off{repCLsortLents(a);return}
  slices.Reverse(left);slices.Reverse(right);slices.Reverse(a[:n])
 }
 marker:=a[n]
 j:=sort.Search(n,func(j int)bool{return a[j].off>marker.off})
 copy(a[j+1:],a[j:n]);a[j]=marker
}

'''+s[i:]
if mode=='typed':
 old='sort.SliceStable(a, func(i, j int) bool { return a[i].off < a[j].off })'
 a=s.index('func repCLsortLents');z=s.index('\n// Port source:',a)
 p=s[a:z];assert p.count(old)==1
 s=s[:a]+p.replace(old,'slices.SortStableFunc(a,func(i,j repCLlent)int{return cmp.Compare(i.off,j.off)})')+s[z:]
Path(dst).write_text(s)
