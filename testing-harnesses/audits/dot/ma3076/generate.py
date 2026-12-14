from pathlib import Path
import hashlib,sys
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
lo=s.index("func nsCmpBS(")
hi=s.index("\nfunc (t *nsTable) page(",lo)
stock=s[lo:hi].replace("func nsCmpBS(","func ma3076Scalar(",1)
plugin=Path("ma3074/trial.inc").read_text()
start=plugin.index("func directOrder")
plugin=plugin[start:].replace("nsCmpBS(","ma3076Scalar(")
s=s[:lo]+"""var ma3076Arm atomic.Uint32 // test only
func nsCmpBS(b []byte,s string) int {
  switch ma3076Arm.Load() {
  case 1: return directOrder(b,s)
  case 2:
    if len(b)!=0 && len(s)!=0 && b[0]!=s[0] {return cmp.Compare(b[0],s[0])}
    return directOrder(b,s)
  case 3:return gatedWord(b,s)
  default:return ma3076Scalar(b,s)
  }
}
"""+stock+plugin+s[hi:]
Path(sys.argv[2]).write_text(s)

test=Path("ma3068/list_test.go").read_text().replace("ma3068","ma3076").replace("MA3068","MA3076")
test=test.replace('"bytes"', '"bytes"\n    "archive/tar"\n    "compress/gzip"\n    "path/filepath"\n    "sort"')
a="    must(s.nsConsolidate(true))"
assert test.count(a)==1
test=test.replace(a,"""    var pointKeys []string
    for _,f:=range []string{"cmake-4.3.6.tar.gz","curl-8.24.0.tar.gz"} {
       keys:=ma3076ArchiveKeys(t,filepath.Join(os.Getenv("MA3076_ARCHIVES"),f))
       for i:=0;i<len(keys);i+=max(1,len(keys)/360) {
           k:="real/"+f+"/"+keys[i]
           put(k)
           pointKeys=append(pointKeys,k)
       }
    }
    for j:=0;j<300;j++ {
        k:=fmt.Sprintf("long/%s/%04d",strings.Repeat("shared/",71),j)
        put(k)
        pointKeys=append(pointKeys,k)
    }
    must(s.nsConsolidate(true))""")
test=test.replace('{"root","","/","",2},','''{"root","","/","",2},
       {"archive-cmake","real/cmake","/","",16},
       {"archive-curl","real/curl","", "",280},
       {"long","long/","", "",250},
       {"long-late","long/","", "long/"+strings.Repeat("shared/",71)+"/0220",7},''')
test=test.replace("for _,q:=range cases[:7]","for _,q:=range cases")
idx=test.index('\n}\n\nfunc ma3076Timing')
test=test[:idx]+"""
    for i,k:=range pointKeys {
       ma3076Arm.Store(0)
       s.mu.Lock();want,err:=s.objFind("bkt",k);s.mu.Unlock();must(err)
       if want==nil {t.Fatal("stock point missing",k)}
       for a:=uint32(1);a<5;a++ {
         ma3076Arm.Store(a)
         s.mu.Lock();got,err:=s.objFind("bkt",k);s.mu.Unlock();must(err)
         if !reflect.DeepEqual(want,got){t.Fatalf("point %d differed mode=%d",i,a)}
       }
    }
    t.Logf("MA3076 exact point controls=%d",len(pointKeys)*4)
    for _,kind:=range []string{"archive","long"} {
        var candidates []string
        for _,k:=range pointKeys {if strings.HasPrefix(k,kind+"/") || (kind=="archive"&&strings.HasPrefix(k,"real/")){candidates=append(candidates,k)}}
        for rep,order:=range orders {
           for _,arm:=range order{
               ma3076Arm.Store(arm)
               const n=2000
               var a,b runtime.MemStats
               runtime.ReadMemStats(&a);c:=ma3076CPU();start:=time.Now()
               for i:=0;i<n;i++ {
                 k:=candidates[i*37%len(candidates)]
                 if i%3==0 {k+="-absent"}
                 s.mu.Lock();got,err:=s.objFind("bkt",k);s.mu.Unlock();must(err)
                 if (got==nil)!=(i%3==0){t.Fatalf("point changed %q",k)}
               }
               wall,cpu:=time.Since(start).Nanoseconds(),ma3076CPU()-c
               runtime.ReadMemStats(&b)
               t.Logf("MA3076_POINT shape=%s rep=%d arm=%d cpu-ns=%d wall-ns=%d bytes=%d",kind,rep,arm,cpu/n,wall/n,(b.TotalAlloc-a.TotalAlloc)/n)
           }
        }
    }"""+test[idx:]
helper=Path("ma3073/pages_test.go").read_text()
helper=helper[helper.index("func ma3073Names("):helper.index("func TestMA3073CapturedPages")]
test+=helper.replace('ma3073Names','ma3076ArchiveKeys')
Path(sys.argv[3]).write_text(test)
