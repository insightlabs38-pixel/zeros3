from pathlib import Path
p=Path(__file__).parent; s=Path('studies/3863/regression_test.go').read_text()
s=s.replace('TestBacklogALPHybridRestart3863','TestBacklogALPActualColumnRanges3876')
needle='choices := make([][]alpChoice3739, len(src))'
assert s.count(needle)==1
s=s.replace(needle,'''type selectedRange struct{ Offset, Length int64; SHA string }
 type selectedQuery struct{ Kind string; Ranges []selectedRange }
 var workload struct { Sources []struct{File,SHA string;Bytes int64;Queries []selectedQuery} }
 trace,e:=os.ReadFile("/tmp/zs-resume/studies/3876/out/producer.json");must(e);must(json.Unmarshal(trace,&workload))
 if len(workload.Sources)!=len(src){t.Fatal("actual physical workload")}
 for j,x:=range src{if filepath.Base(x.file)!=workload.Sources[j].File||x.sha!=workload.Sources[j].SHA{t.Fatal("workload source binding")}}
 '''+needle)
a=s.index('\t\t\tfor _, off := range []int64{0, int64(len(raw) / 2), int64(len(raw) - 97)} {')
b=s.index('\n\t\t\tid := sha256.Sum256(recipe)',a)
s=s[:a]+'''for _,query:=range workload.Sources[i].Queries {
   for _,rg:=range query.Ranges {
    var selected bytes.Buffer
    _,e:=repPQDecodeRange(&selected,recipe,get,rg.Offset,rg.Length,lim);must(e)
    if int64(selected.Len())!=rg.Length||fmt.Sprintf("%x",sha256.Sum256(selected.Bytes()))!=rg.SHA||!bytes.Equal(selected.Bytes(),raw[rg.Offset:rg.Offset+rg.Length]){t.Fatal("verified actual range closure")}
   }
  }'''+s[b:]
s=s.replace('stored, allocated, whole, selected int64','stored, allocated, whole int64\n  selected [3]int64')
s=s.replace('var whole, selected int64','var whole int64\n  var selected [3]int64')
a=s.index('\t\t\tfor _, off := range []int64{0, int64(len(src[j].raw) / 2), int64(len(src[j].raw) - 97)} {')
b=s.index('\n\t\t}\n\t\treturn result',a)
s=s[:a]+'''for _,query:=range workload.Sources[j].Queries {
    idx:=0;switch query.Kind {case "footer":idx=0;case "narrow":idx=1;case "wide":idx=2;default:t.Fatal("query class")}
    for _,rg:=range query.Ranges {
     read=0
     off,n:=rg.Offset,rg.Length
     if c.recipe {
      v,e:=get(c.id);must(e);var out bytes.Buffer
      _,e=repPQDecodeRange(&out,v,get,off,n,lim);must(e)
      if int64(out.Len())!=n||fmt.Sprintf("%x",sha256.Sum256(out.Bytes()))!=rg.SHA||!bytes.Equal(out.Bytes(),src[j].raw[off:off+n]){t.Fatal("actual recipe column")}
     }else{
      b,at,full,e:=s.casReadSpan(c.id,int64(len(src[j].raw)),off,n,nil);must(e)
      if at>off||off-at+n>int64(len(b))||!bytes.Equal(b[off-at:off-at+n],src[j].raw[off:off+n])||fmt.Sprintf("%x",sha256.Sum256(b[off-at:off-at+n]))!=rg.SHA{t.Fatal("actual raw column")}
      if full&&sha256.Sum256(b)!=c.id{t.Fatal("raw fallback")}
      read+=int64(len(b))
     }
     selected[idx]+=read
    }
   }'''+s[b:]
s=s.replace('if (log == 0 && nraw != len(sel)) || (log != 0 && nraw == 0) {','if log != 0 && nraw == 0 {')
s=s.replace('if log == 0 {\n\t\t\t\t\twant := int64(268838)','if log == 0 && slices.Equal(p.lanes, makeRawLanes3876(len(p.lanes))) {\n\t\t\t\t\twant := int64(268838)')
s=s.replace('"sort"','"sort"\n "slices"')
s=s.replace('3selectedLogical=%d", p.lanes, log, p.stored, p.allocated, p.whole, p.selected)','footer=%d narrow=%d wide=%d", p.lanes, log, p.stored, p.allocated, p.whole, p.selected[0],p.selected[1],p.selected[2])')
s+='\nfunc makeRawLanes3876(n int) []string { x:=make([]string,n);for i:=range x{x[i]="raw"};return x }\n'
p.joinpath('regression_test.go').write_text(s)
