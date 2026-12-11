from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
t=(q/'ma1353/src/ma1353_list_handles_linux_test.go').read_text().replace('MA1353','MA1354').replace('ma1353','ma1354').replace('ListManifestHandles','ManifestOrder')
t=t.replace('"runtime"','"runtime"\n"slices"\n"cmp"')
a='{"clustered", 2, 768}, {"interleaved", 12, 128}'
assert a in t
t=t.replace(a,'{"clustered",2,768},{"interleaved",72,22},{"fd-saturated",72,22}')
a='t.Run(lane.name, func(t *testing.T) {'
t=t.replace(a,a+'\n if lane.name=="fd-saturated"{t.Setenv("ZEROS3_PACK_FDS","16")}')
t=t.replace('lane.name == "interleaved"','lane.name != "clustered"')
t=t.replace('for slot := range 2 {','for slot := range 3 {').replace('(pair + slot) % 2','(pair + slot) % 3')
a='got := make([]time.Time, 0, len(page.contents))'
assert t.count(a)==1
t=t.replace(a,'''got := make([]time.Time, len(page.contents))
 type key struct{index int;pack int32;off uint64}
 var order []key
 if mode!=0{
    order=make([]key,len(page.contents))
    for i,obj:=range page.contents {
      pos,ok:=s.packLookup(obj.entry.manifestSHA256)
      order[i]=key{index:i,pack:-1}
      if ok{order[i].pack=pos.pack;order[i].off=pos.off}
    }
    slices.SortFunc(order,func(a,b key)int{return cmp.Or(cmp.Compare(a.pack,b.pack),cmp.Compare(a.off,b.off),cmp.Compare(a.index,b.index))})
 }''')
a='for _, obj := range page.contents {'
assert t.count(a)==1
t=t.replace(a,'for i:=range page.contents {\n pos:=i;if mode!=0{pos=order[i].index};obj:=page.contents[pos]')
t=t.replace('if mode == 0 {\n\t\t\t\t\t\t\ttm, e', 'if mode != 2 {\n\t\t\t\t\t\t\ttm, e')
t=t.replace('got = append(got, tm)','got[pos]=tm')
(p/'src/ma1354_list_handles_linux_test.go').write_text(t)
