import pathlib,hashlib,subprocess,tempfile,os,json,re,ast
p=pathlib.Path(__file__).parent
base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-2514-format.go');s=base.read_text()
const=['cdcMinChunkSize','cdcTargetChunkSize','cdcMaxChunkSize','cdcMaskS','cdcMaskL','cdcGearSeed'];pre=(p.parent/'2506/preflight-content.py').read_text();vals={}
for n in ast.parse(pre).body:
 if isinstance(n,ast.Assign) and any(isinstance(x,ast.Name) and x.id=='main' for x in n.targets):vals[n.targets[0].id]=ast.literal_eval(n.value)
source=r'''
type cr struct{sha [32]byte;n int}
func inner(b []byte, target int, outer bool, w *pqWalk)(int,int){
 if len(b)<47||b[25]!=0xd3{return 0,0}
 at,end,ok:=cframePhysicalStart(b);if !ok||end>int64(len(b)){return 0,0}
 if !outer {w.places=[]pqCut{{at,1},{end,cdcFormatMinSegment}}}
 total,chosen:=0,0
 for at<end {
  n,ok:=cframePhysicalChunk(b[at:],end-at,true);if !ok {panic("actual producer geometry")}
  nb:=int(binary.LittleEndian.Uint32(b[at+8:]));ss:=make([]int,nb)
  for j:=range ss {ss[j]=int(binary.LittleEndian.Uint32(b[at+32+int64(4*j):]))}
  sort.Ints(ss);if ss[0]!=32+4*nb{panic("unexpected first block")};ss=append(ss,int(n))
  for j:=0;j<nb;j++ {st,z:=ss[j],ss[j+1];if st<32+4*nb||z<=st||z>int(n){panic("actual block bounds")}
   total++;length:=z-st
   if length<cdcFormatMinSegment{continue}
   h:=sha256.Sum256(b[at+int64(st):at+int64(st+min(64,length))])
   if length>=target||int(binary.LittleEndian.Uint32(h[:4])%uint32(target))<length{
    w.places=append(w.places,pqCut{at+int64(st),cdcFormatMinSegment});chosen++
   }
  }
  at+=n
 }
 slices.SortFunc(w.places,func(a,b pqCut)int{if a.at<b.at{return -1};if a.at>b.at{return 1};if a.least<b.least{return -1};if a.least>b.least{return 1};return 0})
 w.places=slices.CompactFunc(w.places,func(a,b pqCut)bool{return a.at==b.at})
 return total,chosen
}
func chunk(b []byte,target int,outer bool)([]cr,int64,int,int){var w pqWalk;w.feed(b);w.finish();total,chosen:=0,0;if target>0{total,chosen=inner(b,target,outer,&w)};var out []cr;for at:=0;at<len(b);{n,_,_:=cdcCutLimited(&w,int64(at),b[at:],0,0);if n==0{n=min(len(b)-at,cdcMaxChunkSize)};if n<1||n>len(b)-at{panic("size")};out=append(out,cr{sha256.Sum256(b[at:at+n]),n});at+=n};return out,w.cuts,total,chosen}
func main(){f:=map[string]string{};b,_:=os.ReadFile(os.Args[1]);if e:=json.Unmarshal(b,&f);e!=nil{panic(e)};var names []string;for x:=range f{if len(x)>4&&x[len(x)-4:]=="-old"{names=append(names,x[:len(x)-4])}};sort.Strings(names)
 for _,name:=range names{a,e:=os.ReadFile(f[name+"-old"]);if e!=nil{panic(e)};b,e:=os.ReadFile(f[name+"-new"]);if e!=nil{panic(e)}
 for _,arm:=range []struct{target int;outer bool}{{0,true},{4096,true},{8192,true},{16384,true},{32768,true},{8192,false},{16384,false},{32768,false}}{
  r,i,x,y:=chunk(a,arm.target,arm.outer);s,j,z,q:=chunk(b,arm.target,arm.outer);known:=map[[32]byte]bool{};for _,v:=range r{known[v.sha]=true};n:=0;for _,v:=range s{if !known[v.sha]{n+=v.n}}
  fmt.Printf("%s target=%d outer=%t rows=%d/%d format=%d/%d available=%d/%d chosen=%d/%d unmatched=%d\n",name,arm.target,arm.outer,len(r),len(s),i,j,x,z,y,q,n)
 }}
}
'''
f={};d=pathlib.Path('/workspace/scratch/59970b1bf780/zs-b2b2509')
for name in ('batch8','batch32','batch128'):
 f[name+'-old']=str(d/(name+'.b2'));f[name+'-new']=str(d/(name+'-changed.b2'))
for r in json.loads((p.parent/'2514/fresh.json').read_text()):f[r['name']+'-old']=r['old']['path'];f[r['name']+'-new']=r['new']['path']
for r in json.loads((p/"fresh.json").read_text()):f[r["name"]+"-old"]=r["old"]["path"];f[r["name"]+"-new"]=r["new"]["path"]
with tempfile.TemporaryDirectory(dir='/workspace/scratch/59970b1bf780/zs-native-stage-tmp') as d:
 d=pathlib.Path(d);(d/'paths.json').write_text(json.dumps(f));a=s.index('var gearTable = buildGearTable()');z=s.index('type cdcChunker struct',a)
 c='\n'.join(re.search(r'^\s*'+k+r'\s*=.*$',s,re.M).group().strip() for k in const)
 go=vals['main'].replace('CONSTANTS',c)+s[a:z]+source;(d/'scanner.go').write_text(go)
 print('proposal source SHA',hashlib.sha256(base.read_bytes()).hexdigest(),'exact extraction+inner oracle SHA',hashlib.sha256(go.encode()).hexdigest(),flush=True)
 subprocess.run(['go','run',str(d/'scanner.go'),str(d/'paths.json')],check=True)
