from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1465/src/ma1465_test.go').read_text().replace('1465','1466').replace('RealHotPackMetadataMix','GuardedLiteralContext')
s=s.replace('for _, sealEvery := range []int{24, 64, 128} {','for mi,shape:=range []string{"aligned","rotated","shifted"} {\n sealEvery:=64\n _=mi')
s=s.replace('var train []manifestV1','var train []manifestV1\n training:=map[[32]byte]bool{}')
x='''_, e = s.PutObject("source", k, v.b, "application/octet-stream", meta)'''
assert s.count(x)==1
s=s.replace(x,'''if i>=48{
                  if shape=="rotated"{meta["member-parent"]=fmt.Sprintf("rotated-parent-%d",i%11)}
                  if shape=="shifted"{meta=map[string]string{"mirror-location":fmt.Sprintf("mirror-%d",i%7),"capture-window":fmt.Sprintf("generation-%d",i),"content-container":"relocated-source-snapshot"}}
                }
                _, e = s.PutObject("source", k, v.b, "application/octet-stream", meta)''')
s=s.replace('train = append(train, m)','train = append(train,m);training[sha256.Sum256(raw)]=true')
s=s.replace('mans, n := 0, 0','mans,n:=0,0\n overlap:=false')
s=s.replace('if manifest[x.sha] {','if training[x.sha]{overlap=true}\n if manifest[x.sha] {')
s=s.replace('if !eligible || n < smallContextMinRecords {','if overlap||!eligible || n < smallContextMinRecords {')
a=s.index('\n\t\t\t\tvar vals ')
b=s.index('\n\t\t\t}\n\t\t\tmustOK(t, s.Close())',a)
s=s[:a]+'''
            var vals [2]struct{size,blocks,ns,net int64;presets,held int; id [32]byte; route string}
            for arm:=range vals{
             start:=time.Now()
             var path string
             var es []packEntry
             var e error
             var predicted int64
             if arm==0{
              path,es,e=s.stagePack(tierHot,cs,read,func(_ compactCandidate,e error)error{return e},newBlockCompressor(true,0))
             }else {
              path,es,vals[arm].route,predicted,vals[arm].net,vals[arm].held,e=ma1466LiteralRescue(s,cs,read,ctx)
             }
             vals[arm].ns=time.Since(start).Nanoseconds();mustOK(t,e)
             proof,rows,e:=verifyPackFile(path);mustOK(t,e)
             if len(rows)!=len(es){t.Fatal("incomplete pack verification")}
             body,e:=os.ReadFile(path);mustOK(t,e)
             vals[arm].id=sha256.Sum256(body)
             if arm==1&&predicted!=proof.size{t.Fatal("exact size calculation did not match the packed file",predicted,proof.size)}
             ordinary:=0
             for _,row:=range rows{
              if row.codec==packCodecPreset{vals[arm].presets++}
              if !isPackDict(row.codec){
               if len(inputs[row.sha])!=int(row.logical){t.Fatal("different canonical record")}
               ordinary++
              }
             }
             if ordinary!=n{t.Fatal("missing native row")}
             fs,e:=os.Stat(path);mustOK(t,e)
             st,ok:=fs.Sys().(*syscall.Stat_t);if !ok{t.Fatal("missing file allocation")}
             vals[arm].size,vals[arm].blocks=proof.size,st.Blocks*512
             mustOK(t,os.Remove(path))
            }
            a,b:=vals[0],vals[1]
            if b.route!="literal"&&a.id!=b.id{t.Fatal("guarded unchanged route changed the stock pack")}
            if b.route=="literal"&&(a.presets!=0||a.size-b.size!=b.net||b.net<4096){t.Fatal("literal route failed exact non-regression")}
            t.Logf("MA1466 priced family=%s shift=%s pack=%d n=%d route=%s stock=%d alt=%d stock_blocks=%d alt_blocks=%d net=%d held=%d stock_ns=%d alt_ns=%d",
              name,shape,pi,n,b.route,a.size,b.size,a.blocks,b.blocks,b.net,b.held,a.ns,b.ns)
'''+s[b:]
(p/'src/ma1466_test.go').write_text(s)
