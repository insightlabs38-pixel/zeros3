from pathlib import Path
p=Path('/tmp/zs-resume/studies/2443/regression_test.go').read_text()
p=p.replace('TestBacklogActualIncrementalActionStages2443','TestBacklogTelemetryActionHoldout2449')
p=p.replace('"compress/gzip"\n','').replace('"go/format"\n','').replace('"go/parser"\n','').replace('"go/token"\n','').replace('"path/filepath"\n','').replace('"strings"\n','')
p=p.replace('"encoding/binary"','"encoding/binary"\n"encoding/json"')
a=p.index('\troot := ');b=p.index('\n\tdir := t.TempDir()',a)
p=p[:a]+'''    corpus,e:=os.ReadFile("/workspace/scratch/59970b1bf780/zs-prom2373/20kseries.json");must(e)
    if fmt.Sprintf("%x",sha256.Sum256(corpus))!="87d2636962fe2b4de398ef920f737151876502cca8110be788d642560cbbd7c4"{t.Fatal("actual telemetry fixture")}
    rows:=bytes.Split(bytes.TrimSuffix(corpus,[]byte("\\n")),[]byte("\\n"))
    if len(rows)!=20000{t.Fatal("actual series count",len(rows))}
    inputs:=map[string][]byte{}
    for i:=range 64{
     lo,hi:=i*len(rows)/64,(i+1)*len(rows)/64
     inputs[fmt.Sprintf("shard-%03d",i)]=append(bytes.Join(rows[lo:hi],[]byte("\\n")),'\\n')
    }
    exe,e:=os.ReadFile("/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go");must(e)
    if fmt.Sprintf("%x",sha256.Sum256(exe))!="1db869c560a193573a71be466a34e0d4abb7792d78165c6102cdda069276a3a8"{t.Fatal("toolchain")}
'''+p[b:]
p=p.replace('declared-content-only-pure-go-format-gzip-ordered-index:v1:', 'declared-pure-telemetry-jsonl-count-ordered-index:v1:')
a=p.index('\tcanon := func');b=p.index('\n\ttype job struct',a)
p=p[:a]+'''    canon:=func(b []byte)[]byte{
      var out bytes.Buffer
      for _,line:=range bytes.Split(bytes.TrimSuffix(b,[]byte("\\n")),[]byte("\\n")){
       var labels map[string]string;must(json.Unmarshal(line,&labels))
       data,e:=json.Marshal(labels);must(e);out.Write(data);out.WriteByte('\\n')
      }
      return out.Bytes()
    }
    compress:=func(b []byte,kind int)[]byte{
      counts:=map[string]int{}
      for _,line:=range bytes.Split(bytes.TrimSuffix(b,[]byte("\\n")),[]byte("\\n")){
       var labels map[string]string;must(json.Unmarshal(line,&labels))
       if kind==0{counts[labels["__name__"]]++}else{for key:=range labels{counts[key]++}}
      }
      x,e:=json.Marshal(counts);must(e);return x
    }
'''+p[b:]
p=p.replace('key("canonical", "ast-no-comments", b)','key("canonical", "ordered-jsonl", b)').replace('key("compress", fmt.Sprint(level), b)','key("summary", fmt.Sprint(level), b)')
p=p.replace('if [3]int{a.misses, b.misses, c.misses} != expectedMisses {','if expectedMisses[0]>=0 && [3]int{a.misses, b.misses, c.misses} != expectedMisses {')
p=p.replace('label, len(keys), expectedMisses, [3]int{a.hits, b.hits, c.hits}', 'label, len(keys), [3]int{a.misses,b.misses,c.misses}, [3]int{a.hits, b.hits, c.hits}')
a=p.index('\trun("initial"');b=p.index('\n\tv, e := s.Verify(true)',a)
p=p[:a]+'''    run("initial",0,[3]int{64,64,1})
    run("unchanged",0,[3]int{0,0,0})
    p:="shard-000"
    inputs[p]=append([]byte("  "),inputs[p]...)
    run("whitespace-only",0,[3]int{1,0,0})
    edit:=func(metric bool){
      lines:=bytes.SplitN(inputs[p],[]byte("\\n"),2)
      var labels map[string]string;must(json.Unmarshal(lines[0],&labels))
      if metric{labels["__name__"]="dot_study_metric_holdout"}else{labels["dot_study_new_label"]="explicit heldout value"}
      b,e:=json.Marshal(labels);must(e)
      inputs[p]=append(append(b,'\\n'),lines[1]...)
    }
    edit(false);run("nonmetric-label",0,[3]int{1,0,0})
    edit(true);run("changed-metric",0,[3]int{1,1,1})
    inputs["renamed"]=inputs["shard-001"];delete(inputs,"shard-001")
    run("rename",0,[3]int{0,0,1})
    run("changed-projection",1,[3]int{0,64,1})
    // Explicit existing head-cache trimming. This is not a claim about
    // whole physical retained bytes across older generations.
    trim,e:=s.actCommit(tree.Tree,&actSet{},0,2<<20,0);must(e)
    if trim.TrimmedActions==0{t.Fatal("actual byte budget did not trim",trim)}
    t.Logf("native head trim actions=%d blobs=%d bytes=%d",trim.TrimmedActions,trim.TrimmedBlobs,trim.TrimmedBytes)
    run("after-budget-trim",1,[3]int{-1,0,0})
    s.sealSegments();must(s.Close());s,e=OpenStore(dir);must(e)
    run("reopened",1,[3]int{0,0,0})
'''+p[b:]
Path('/tmp/zs-resume/studies/2449/regression_test.go').write_text(p)
