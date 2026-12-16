from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4178","4194").replace("MA4194_ROOT","MA4144_ROOT")
s=s.replace('"sync/atomic"','').replace('"runtime"','').replace('"time"','')
s=s.replace('var ma4194Probe atomic.Int32','').replace('var ma4194Fallbacks atomic.Int64','')
s=s.replace('defer func() { ma4194Probe.Store(0) }()', '').replace('ma4194Probe.Store(0)','')
s=s.replace('forced := int64(0)','')
i=s.index('rounds := 4')
j=s.index('\n\t\t\t}\n\t\t\tt.Log("MA4194 exact:',i)
s=s[:i]+'''
                var out bytes.Buffer
                var u io.Reader=bytes.NewReader(units.Bytes())
                if f.Arm=="concat"{u=io.LimitReader(u,int64(units.Len()))}
                n,e:=repZSReplay(&out,parsed.Raw,u,bytes.NewReader(plain.Bytes()),repZstdLimits())
                mustOK(t,e)
                if n!=int64(len(raw))||!bytes.Equal(out.Bytes(),raw){t.Fatal("compressed bytes changed")}
''' + s[j:]
s=s.replace('if forced <= 0 {\n\t\tt.Fatal("native dense fallback did not execute")\n\t}', '')
s+='''
func TestMA4194ForcedFallback(t *testing.T){
    raw,e:=os.ReadFile(filepath.Join(os.Getenv("MA4144_ROOT"),"fixture","curl-short.zst"));mustOK(t,e)
    var plain,units bytes.Buffer
    _,e=repZSParse(bytes.NewReader(raw),&plain,&units,repZSOptions{repZSLimits:repZstdLimits()})
    mustOK(t,e)
    const window=8<<20
    length:=int64(plain.Len())
    a:=repZSnewMatchModelBounded(window,window,length)
    b:=repZSnewMatchModelBounded(window,window,0)
    if a.sparse==nil||b.sparse!=nil{t.Fatal("fixture not exercising sparse and dense models")}
    a.probe=1 // force collision fallback using the genuine writer plaintext
    v:=&repZSblockView{buf:plain.Bytes(),end:length}
    a.advance(v,length);b.advance(v,length)
    if a.sparse!=nil||len(a.head)!=len(b.head){t.Fatal("forced dense migration absent")}
    for i,p:=range a.head{if p!=b.head[i]{t.Fatal("changed migrated head",i)}}
    for i:=range int(a.ins){if a.prev[uint32(i)&a.mask]!=b.prev[uint32(i)&b.mask]{t.Fatal("changed predecessor",i)}}
    t.Log("MA4194 exact: genuine plaintext same migrated head and predecessor links")
}
'''
b.write_text(s)
