from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().split("var ma3240Sink",1)[0]
s=s.replace("ma3240Fixture","ma3246Fixture").replace("MA3240","MA3246")
s=s.replace("\tdefer ma3240Fast.Store(false)\n","")
s=s.replace("func(observed, fast bool)","func(observed bool)")
s=s.replace("\t\t\t\tma3240Fast.Store(fast)\n","")
i=s.index("\t\t\tfor _, obs := range []bool{false, true}")
n=s.index("\n\t\t})",i)
s=s[:i]+'''            a,_:=run(false)
            c,refs:=run(true)
            if !reflect.DeepEqual(a,c){t.Fatalf("observer-equivalent results differ: no obs=%+v observed=%+v",a.Issues,c.Issues)}
            if a.MultipartRootCount!=128||a.directChunks==nil{t.Fatal("required counters not exercised")}
            observed:=0
            for _,r:=range refs{
                if r.Scope!=scopeMultipart{continue}
                observed++
                for _,x:=range r.Refs{if _,e:=decodeHexSHA256(x.SHA256);e!=nil{t.Fatal("observer received malformed ref")}}
            }
            if observed!=128{t.Fatal("missing part callbacks",observed)}
            if damage&&len(a.Issues)!=2{t.Fatal("must validate and report both bad refs",a.Issues)}
            t.Logf("MA3246 exact multipart checks rows=128 bad_refs=%v",damage)
'''+s[n:]
assert "ma3240" not in s
b.write_text(s)
