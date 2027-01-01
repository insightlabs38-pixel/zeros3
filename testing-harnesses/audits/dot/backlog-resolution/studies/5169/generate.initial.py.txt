from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='5aaa8d8083c6c472bd2912d665cd45382bbad3fd27a7dfa220fa65fb523d1d0e'
s=b.decode().replace('5154','5169').replace('TestNativeIndexGroupedPages5169','TestNativeGroupedBaseOverlay5169')
s=s.replace('test-only grouped live posting map','test-only grouped base posting map').replace('phase < 3','phase < 4').replace('n = 1024\n\t\t\t}','n = 1024\n\t\t\t} else if phase == 3 { n=4096 }')
a=s.index('\t\tm := ix.merge(nil, "", "", false)');z=s.index('\t\tnow := map[string][]byte{}',a)
s=s[:a]+'''        m := ix.merge(nil, "", "", false)
        var full []idxEdit
        for p,ok:=m.live();ok;p,ok=m.live(){p.val=bytes.Clone(p.val);full=append(full,p)}
        must(m.err);if len(full)!=len(src){t.Fatal("live posting count",len(full))}
        groups:=map[string][]idxEdit{};var base []idxEdit
        reg:=ix.region(idxBase,"","",false,0)
        for {k,raw,ok,e:=reg.step();must(e);if !ok{break}
          v,e:=s.idxRowValue(raw);must(e);p:=idxEdit{key:k,val:bytes.Clone(v)};if p.gone(){t.Fatal("base tombstone")}
          gk,e:=groupKey5169(ix,k);must(e);groups[gk]=append(groups[gk],p);base=append(base,p)
        }
'''+s[z:]
s=s.replace('Key: k, Value: v','Key: "\\x01"+k, Value: v').replace('Key: k})','Key: "\\x01"+k})')
a=s.index('\t\tif len(ops) > 0 {');z=s.index('\t\tprev = now',a)
s=s[:a]+'''        var groupNode int64
        if len(ops)>0{r,e:=s.RecordsCommit(g.ID,&RecordBatch{Expect:g.Gen,Ops:ops});must(e);g=r.Root;groupNode=r.NodeBytes}
        t.Logf("phase=%d runs=%d native_run_rows=%d base_posts=%d live=%d native_index_rows=%d native_index_value_bytes=%d grouped_rows=%d generic_bytes=%d adaptive_bytes=%d binary_groups=%d changed_base_groups=%d group_node_bytes=%d native_refresh_node_bytes=%d native_folded=%d",phase,len(ix.st.Runs),ix.st.runRows(),len(base),len(full),ix.rd.root.Records,ix.rd.root.ValueBytes,g.Records,generic,adapt,binaryGroups,len(ops),groupNode,ixr.NodeBytes,ixr.Folded)
'''+s[z:]
a=s.index('\t\tpos := 0');z=s.index('\t\tprefix := "n"',a)
s=s[:a]+'''        pos:=0
        _,e=rd.Scan(RecordsScan{From:"\\x01",To:"\\x02",Values:true,Limit:recScanMax},func(r Record)error{
          es,e:=decodeGroup5169(r.Key[1:],r.Value);if e!=nil{return e}
          for _,p:=range es{if pos>=len(base)||p.key!=base[pos].key||!bytes.Equal(p.val,base[pos].val){return fmt.Errorf("base posting differs")};pos++}
          return nil
        });must(e);if pos!=len(base){t.Fatal("base rows",pos,len(base))}
        merged,st:=overlay5169(ix,rd,"","","","",false)
        pos=0;for p,ok:=merged.live();ok;p,ok=merged.live(){if pos>=len(full)||p.key!=full[pos].key||!bytes.Equal(p.val,full[pos].val){t.Fatal("merged live posting differs",pos)};pos++}
        must(merged.err);if pos!=len(full){t.Fatal("live rows",pos,len(full))}
        t.Logf("phase=%d full_overlay_rows=%d group_reads=%d decoded=%d group_value_bytes=%d exact=true",phase,pos,st.groups,st.posts,st.raw)
'''+s[z:]
a=s.index('\t\t\t\tvar got []string');z=s.index('\t\t\t\tnext := ""',a)
s=s[:a]+'''                var got []string;last:="";more:=false
                merged,stats:=overlay5169(ix,rd,gl,gh,lo,hi,q.Reverse)
                for p,ok:=merged.live();ok;p,ok=merged.live(){
                 if len(got)==q.Limit{more=true;break}
                 v,e:=ix.entry(p);must(e);b,e:=json.Marshal(v);must(e);got=append(got,string(b));last=p.key
                }
                must(merged.err)
                groupsRead,postsDecoded,rawBytes:=stats.groups,stats.posts,stats.raw
'''+s[z:]
a=s.index('func TestNativeGroupedBaseOverlay5169(')
helper='''type groupStats5169 struct{groups,posts,raw int}
func overlay5169(ix *IndexReader,rd *RecordsReader,gl,gh,lo,hi string,down bool)(*idxMerge,*groupStats5169){
    stats:=&groupStats5169{}
    start,end:="\\x01"+gl,"\\x01"+gh;if gh==""{end="\\x02"}
    var next func()(string,[]byte,bool,error)
    if down{d:=rd.s.idxDownFrom(rd.root.tree,end);next=func()(string,[]byte,bool,error){k,b,ok:=d.next();if !ok||k<start{return "",nil,false,d.err};return k,b,true,nil}}else{
      it:=rd.view.iter(start);next=func()(string,[]byte,bool,error){if !it.next()||it.key>=end{return "",nil,false,it.err()};return it.key,it.val,true,nil}
    }
    var es []idxEdit
    src:=&idxSource{rank:len(ix.st.Runs)+1,mem:true,step:func()(string,[]byte,bool,error){
      for {
        for len(es)>0{p:=es[0];if down{p=es[len(es)-1];es=es[:len(es)-1]}else{es=es[1:]}
          if p.key>=lo&&(hi==""||p.key<hi){return p.key,p.val,true,nil}
        }
        k,raw,ok,e:=next();if e!=nil||!ok{return "",nil,ok,e}
        if len(k)<2||k[0]!=1{return "",nil,false,fmt.Errorf("group storage namespace")}
        b,e:=rd.s.idxRowValue(raw);if e!=nil{return "",nil,false,e}
        es,e=decodeGroup5169(k[1:],b);if e!=nil{return "",nil,false,e}
        stats.groups++;stats.posts+=len(es);stats.raw+=len(b)
      }
    }}
    m:=ix.mergeRuns(nil,len(ix.st.Runs),lo,hi,down)
    if hi==""||lo<hi{m.advance(src);m.advance(idxMem(ix.long,lo,hi,down,len(ix.st.Runs)+2))}
    return m,stats
}
'''
s=s[:a]+helper+s[a:]
Path(sys.argv[2]).write_text(s)
