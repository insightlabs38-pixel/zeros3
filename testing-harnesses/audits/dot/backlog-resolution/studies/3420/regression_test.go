package main
import("crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"sort";"strings";"testing")
func TestBacklogNativeExtInline3420(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 type row struct{Path,SHA string;Size int64;Inode uint32;Inline bool}
 type receipt struct{Rows []row;TinyInline bool `json:"tiny_inline"`;MediumInline bool `json:"medium_inline"`}
 root:="/workspace/scratch/59970b1bf780";s,e:=OpenStore(t.TempDir());must(e);defer s.Close()
 verify:=func(v *ExtFSView,m receipt,medium bool){
  for _,r:=range m.Rows{x,e:=v.Lookup(r.Path);must(e);if x.Inode!=r.Inode||x.Size!=r.Size||(x.Flags&0x10000000!=0)!=r.Inline{t.Fatal("actual inline identity",r.Path)}
   p:=make([]byte,r.Size);if r.Size>0{n,e:=v.ReadInodeAt(x.Inode,p,0);must(e);if int64(n)!=r.Size{t.Fatal("short inline read")}}
   if fmt.Sprintf("%x",sha256.Sum256(p))!=r.SHA{t.Fatal("exact actual inline data",r.Path)}
   if r.Inline{a,e:=v.Xattrs(x.Inode);must(e);for _,z:=range a{if z.Name=="system.data"{t.Fatal("internal inline payload exposed as metadata")}};if e=v.mapRange(x,0,1,func(int64,int64,int64,bool)error{return nil});e==nil{t.Fatal("inline incorrectly mapped as physical blocks")}}
  }
  var names []string;d,e:=v.Lookup("/tiny");must(e);if d.Flags&0x10000000==0{t.Fatal("actual tiny dir not inline")};must(v.ListDir(d.Inode,func(x ExtFSEntry)error{names=append(names,string(x.Name));return nil}));sort.Strings(names);if strings.Join(names,",")!="a,b"{t.Fatal("actual inline directory",names)}
  l,e:=v.Lookup("/link");must(e);p:=make([]byte,l.Size);_,e=v.ReadInodeAt(l.Inode,p,0);must(e);if string(p)!="f61"{t.Fatal("actual symlink target")}
  if medium{d,e=v.Lookup("/medium");must(e);if (d.Flags&0x10000000!=0)!=m.MediumInline{t.Fatal("actual promotion state")};names=nil;must(v.ListDir(d.Inode,func(x ExtFSEntry)error{names=append(names,string(x.Name));return nil}));sort.Strings(names);if strings.Join(names,",")!="a,b,c,d,e,f"{t.Fatal("actual promoted directory",names)};l,e=v.Lookup("/longlink");must(e);p=make([]byte,l.Size);_,e=v.ReadInodeAt(l.Inode,p,0);must(e);if string(p)!=strings.Repeat("x",100){t.Fatal("actual long link")}}
 }
 for _,n:=range []int{3416,3417}{p:=filepath.Join(root,fmt.Sprintf("zs-ext-inline%d",n),"inline.img");b,e:=os.ReadFile(fmt.Sprintf("/tmp/zs-resume/studies/%d/out/result.json",n));must(e);var m receipt;must(json.Unmarshal(b,&m));f,e:=os.Open(p);must(e);st,e:=f.Stat();must(e);v,e:=OpenExtFS(f,st.Size(),0,0);must(e);verify(v,m,n==3417);must(f.Close())
  if n==3417{vr,e:=s.VolumeImportFile(p,VolumeGeometry{volDefaultBlock,volDefaultFanout});must(e);held,e:=s.VolumeOpenExtFS(vr.Volume,vr.Gen,0,0);must(e);defer held.Close();verify(held,m,true)}
  t.Logf("actual ext4 inline fixture %d exact %d files, inline directory and promoted/long-link controls",n,len(m.Rows))
 }
}
