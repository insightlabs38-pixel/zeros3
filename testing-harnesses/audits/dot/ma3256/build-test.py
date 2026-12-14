from pathlib import Path
import sys
a,b,d,f=map(Path,sys.argv[1:])
s=a.read_text().replace("MA3249","MA3256").replace("ma3249p95","ma3256p95")
s=s.replace("defer ma3249Reserve.Store(false)","defer ma3249Reserve.Store(false)\n defer ma3256Outside.Store(false)",1)
assert s.count("ma3249Reserve.Store(arm == 1)")==1
s=s.replace("ma3249Reserve.Store(arm == 1)","ma3256Outside.Store(arm==1)\n ma3249Reserve.Store(arm==3)")
assert s.count('for i := 0; i < 3; i++ {')==1
s=s.replace('for i := 0; i < 3; i++ {','for i := 0; i < 4; i++ {').replace('(i + j) % 3','(i + j) % 4')
k="ma3249Reserve.Store(false)\n\t\t\twant"
assert s.count(k)==1
s=s.replace(k,"ma3249Reserve.Store(false)\n ma3256Outside.Store(false)\n\t\t\twant")
b.write_text(s)
s=d.read_text()
s=s[:s.index("func TestMA3249ReserveExact")]
s=s.replace('"reflect"','')
s+=r"""
func TestMA3256CensusNotAView(t *testing.T){
 defer ma3256Outside.Store(false)
 defer func(){ma3256After=nil}()
 for _,remove:=range []bool{false,true}{
  s:=ma3249Fixture(t,16384,16384)
  ma3256Outside.Store(true)
  hit:=false
  ma3256After=func(){
   hit=true
   s.mu.Lock()
   defer s.mu.Unlock()
   if remove { delete(s.buckets,"b");return }
   s.uploads["new-after-census"]=&multipartUpload{bucket:"b",key:"a",uploadID:"new-after-census",createdAt:time.Unix(1700000000,0)}
  }
  got,e:=s.ListMultipartUploads("b","","","","",32)
  if !hit{t.Fatal("did not take density census")}
  if remove {
    if e!=errNoSuchBucket{t.Fatal("stale bucket visible",e)}
  }else if e!=nil||len(got.uploads)!=32||got.uploads[0].uploadID!="new-after-census"{
    t.Fatal("stale upload roster used after unlocking",e)
  }
 }
 ma3256After=nil
}
var ma3256Page listMultipartUploadsPage
func BenchmarkMA3256Density(b *testing.B){
 ma3235Fast.Store(true)
 defer ma3235Fast.Store(false)
 defer ma3256Outside.Store(false)
 defer ma3249Reserve.Store(false)
 for _,n:=range []int{512,4096,32768,57344,65536}{
  s:=ma3249Fixture(b,65536,n)
  for arm:=range 4 {
   b.Run(fmt.Sprintf("%d/arm%d",n,arm),func(b *testing.B) {
    ma3256Outside.Store(arm==1)
    ma3249Reserve.Store(arm==3)
    b.ReportAllocs()
    for range b.N{
     var e error
     ma3256Page,e=s.ListMultipartUploads("b","","","","",32)
     if e!=nil{b.Fatal(e)}
    }
   })
  }
 }
}
"""
f.write_text(s)
