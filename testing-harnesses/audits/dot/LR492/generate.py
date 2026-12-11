from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr490/src/lr490_online_pacing_test.go').read_text()
s=s.replace('LR490','LR492').replace('lr490','lr492')
s=s.replace('import (','import (\n "archive/tar"\n "compress/gzip"\n "crypto/sha256"\n "os"\n "path/filepath"\n')
a=s.index('const keys')
b=s.index('const period',a)
s=s[:a]+s[b:]
a=s.index('want := make(') if 'want := make(' in s else s.index('want:=make(')
b=s.index('mustOK(t, s.Close())',a) if 'mustOK(t, s.Close())' in s[a:] else s.index('mustOK(t,s.Close())',a)
new='''
           want := lr492Corpus(t,mixed)
           keys := len(want)
           s,e := OpenStore(root)
           mustOK(t,e); mustOK(t,s.CreateBucket("b"))
           for i,data := range want {
              _,e=s.PutObject("b",fmt.Sprintf("k-%06d",i),data,"application/octet-stream",nil)
              mustOK(t,e)
              if (i+1)%30==0{s.sealSegments()}
           }
           s.sealSegments()
           '''
s=s[:a]+new+s[b:]
a='probe := func(k, off int) {' if 'probe := func(k, off int) {' in s else 'probe:=func(k,off int) {'
assert s.count(a)==1
s=s.replace(a,a+'\n off %= len(want[k])-4096+1',1)
import re
s,n=re.subn(r'%\(size\s*-\s*4096\)', '', s)
assert n==2,n
# LR490's high offered rate overloaded even the no-maintenance first control.
# Retain the burst pattern at half rate for the real-corpus holdout.
s,n=re.subn(r'\*\s*(2|4)\s*\*\s*time.Millisecond',lambda m: '* '+str(2*int(m.group(1)))+' * time.Millisecond',s)
assert n==2,n

s+=r'''
// Read only regular archive members, never extract paths onto disk.
func lr492Corpus(t *testing.T, mixed bool) [][]byte {
 t.Helper()
 dir:=os.Getenv("LR492_INPUT")
 expected:=map[string]string{
  "curl-8.23.0.tar.gz":"e3de77cfa6367083c776a26647fc9f633b538c06c3baa73d931a252ac8f72b49",
  "nginx-1.26.3.tar.gz":"69ee2b237744036e61d24b836668aad3040dda461fe6f570f1787eab570c75aa",
  "jq-1.8.2.tar.gz":"188d03d029e8242a366d2286f07638924afe997120f6057e606f3c7a33984312",
 }
 names:=[]string{"curl-8.23.0.tar.gz"}
 count:=801
 if mixed{names=[]string{"nginx-1.26.3.tar.gz","jq-1.8.2.tar.gz"};count=326}
 var result [][]byte
 for _,n:=range names{
  b,e:=os.ReadFile(filepath.Join(dir,n));mustOK(t,e)
  if fmt.Sprintf("%x",sha256.Sum256(b))!=expected[n]{t.Fatalf("wrong input archive %s",n)}
  zr,e:=gzip.NewReader(bytes.NewReader(b));mustOK(t,e)
  tr:=tar.NewReader(zr)
  for {
   m,e:=tr.Next()
   if e==io.EOF{break}
   mustOK(t,e)
   if !m.FileInfo().Mode().IsRegular()||m.Size<4096||m.Size>131072{continue}
   v,e:=io.ReadAll(tr);mustOK(t,e)
   if int64(len(v))!=m.Size{t.Fatal("short regular member")}
   result=append(result,v)
  }
  mustOK(t,zr.Close())
 }
 if len(result)!=count{t.Fatalf("unexpected regular member count %d vs %d",len(result),count)}
 return result
}
'''
(p/'src/lr492_online_pacing_test.go').write_text(s)
