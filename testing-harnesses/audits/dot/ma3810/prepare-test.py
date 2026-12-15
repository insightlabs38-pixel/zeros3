from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("ma3784","ma3810").replace("MA3784","MA3810")
s=s.replace('"fmt"','"fmt"\n "io"').replace("var ma3810Range bool\n","").replace("\tdefer func() { ma3810Range = false }()\n","")
s=s.replace('arms := []int{0, 1, 2}','arms := []int{1}').replace('arms = []int{2, 1, 0}','arms = []int{1}').replace('\t\t\t\t\tma3810Range = a == 1\n','')
lo=s.index('\t\t\t\t\tif !ma3810Range')
hi=s.index('\t\t\t\t\t\tt.Fatal("candidate',lo)
s=s[:lo]+s[hi:].replace('\t\t\t\t\t\tt.Fatal("candidate','\t\t\t\t\tif materialized != 0 {\n\t\t\t\t\t\tt.Fatal("candidate',1)
s=s.replace('for _, on := range []bool{false, true} {\n\t\t\t\tma3810Range = on','{')
lo=s.index('\t\t\tt.Logf("MA3810 exact:')
extra='''            ctx:=l.s.newAuthCtx()
            defer ctx.close()
            ctx.ranged=true
            whole,_,e:=ctx.body(sha,int64(len(raw)),1);mustOK(t,e)
            full:=make([]byte,len(raw))
            got,e:=whole.ReadAt(full,0)
            if e!=nil||got!=len(raw)||!bytes.Equal(full,raw){t.Fatalf("direct whole base differs %d/%d: %v",got,len(raw),e)}
            dst:=make([]byte,97)
            got,e=whole.ReadAt(dst,int64(len(raw)-29))
            if e!=io.EOF||got!=29||!bytes.Equal(dst[:got],raw[len(raw)-29:]){t.Fatalf("direct clipped EOF differs %d: %v",got,e)}
            if got,e:=whole.ReadAt(dst,int64(len(raw)));got!=0||e!=io.EOF{t.Fatalf("direct EOF differs %d: %v",got,e)}
'''
s=s[:lo]+extra+s[lo:]
assert "ma3810Range" not in s
b.write_text(s)
