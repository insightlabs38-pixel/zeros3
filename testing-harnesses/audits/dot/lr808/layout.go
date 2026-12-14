package main

import(
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "syscall"
 "time"
)
func must(e error){if e!=nil{panic(e)}}
func cpu()int64{var u syscall.Rusage;must(syscall.Getrusage(syscall.RUSAGE_SELF,&u));return u.Utime.Nano()+u.Stime.Nano()}
func abs(root,id string,prefix int)string{
 if prefix==0{return filepath.Join(root,id+".pack")}
 return filepath.Join(root,id[:prefix],id+".pack")
}
func names(dir string, prefix int)[]string{
 top,e:=os.ReadDir(dir);must(e)
 var out []string
 if prefix==0{
  for _,f:=range top{if f.IsDir(){panic("unexpected flat dir")};out=append(out,f.Name())}
  return out
 }
 for _,d:=range top{
  if !d.IsDir()||len(d.Name())!=prefix{panic("wrong prefix dir")}
  entries,e:=os.ReadDir(filepath.Join(dir,d.Name()));must(e)
  for _,f:=range entries{if f.IsDir()||!strings.HasPrefix(f.Name(),d.Name()){panic("wrong prefix member")};out=append(out,f.Name())}
 }
 return out
}
func dirbytes(dir string)int64{
 x,e:=os.Stat(dir);must(e);n:=x.Sys().(*syscall.Stat_t).Blocks*512
 es,e:=os.ReadDir(dir);must(e)
 for _,e:=range es{if e.IsDir(){n+=dirbytes(filepath.Join(dir,e.Name()))}}
 return n
}
func trial(tmp string,n int,raw []byte){
 dirs:=[3]string{}
 for i:=range dirs{dirs[i]=filepath.Join(tmp,fmt.Sprint(i));must(os.Mkdir(dirs[i],0755))}
 keys:=make([]string,n)
 for i:=range n{
  h:=sha256.Sum256(raw[i*64:(i+1)*64]);keys[i]=hex.EncodeToString(h[:])
  f:=abs(dirs[0],keys[i],0);must(os.WriteFile(f,raw[i*64:(i+1)*64],0600))
  for prefix:=1;prefix<3;prefix++{
   q:=abs(dirs[prefix],keys[i],prefix)
   must(os.MkdirAll(filepath.Dir(q),0755));must(os.Link(f,q))
  }
 }
 expected:=names(dirs[0],0)
 if len(expected)!=n{panic("nonunique source file IDs")}
 for p:=range 3{
  v:=names(dirs[p],p)
  if len(v)!=n{panic("wrong directory geometry")}
  for i:=range v{if v[i]!=expected[i]{panic("enumeration altered")}}
  fmt.Printf("LR808 directory n=%d prefix=%d bytes=%d\n",n,p,dirbytes(dirs[p]))
 }
 for _,mode:=range []string{"scan","point"}{
  for pair:=range 7{
   for stage:=range 3{
    p:=(pair+stage)%3
    runtime.GC();var a,z runtime.MemStats;runtime.ReadMemStats(&a)
    c,w:=cpu(),time.Now()
    if mode=="scan"{
     for range 3{v:=names(dirs[p],p);if len(v)!=n{panic("scan changed")}}
    }else{
     for i:=range 4096{
      k:=(i*3527+pair*39)%n
      d,e:=os.ReadFile(abs(dirs[p],keys[k],p));must(e)
      if !bytes.Equal(d,raw[k*64:(k+1)*64]){panic("point bytes changed")}
     }
    }
    dt,wall:=cpu()-c,time.Since(w);runtime.ReadMemStats(&z)
    fmt.Printf("LR808 timing n=%d mode=%s pair=%d arm=p%d cpu=%d wall=%d alloc=%d mallocs=%d\n",n,mode,pair,p,dt,wall.Nanoseconds(),z.TotalAlloc-a.TotalAlloc,z.Mallocs-a.Mallocs)
   }
  }
 }
}
func main(){
 runtime.GOMAXPROCS(2)
 var raw []byte
 for _,name:=range os.Args[1:]{d,e:=os.ReadFile(name);must(e);raw=append(raw,d...)}
 if len(raw)<32768*64{panic("release corpus too short")}
 for _,n:=range []int{4096,32768}{
  tmp,e:=os.MkdirTemp(os.Getenv("LR808_TMP"),"lr808-layout.");must(e)
  func(){defer os.RemoveAll(tmp);trial(tmp,n,raw)}()
 }
}
