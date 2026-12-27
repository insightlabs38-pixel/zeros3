import pathlib,hashlib,subprocess,tempfile,os,json,re
p=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-base235/zeros3.go');assert hashlib.sha256(base.read_bytes()).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';sources={'stock':None,'content-selected':p/'native-content.patch'}
rows=json.loads((p.parent/'2495/fixtures.json').read_text());f={x['name']:x['path'] for x in rows};forbidden=[]
for x in json.loads((p.parent/'2496/data/manifest.json').read_text()):f[x['file'].removesuffix('.b2nd')]=str(p.parent/'2496/data'/x['file'])
for x in json.loads((p/'holdouts.json').read_text()):f[x['name']+'-old']=x['old'];f[x['name']+'-new']=x['new']
for x in json.loads((p/'fresh-holdouts.json').read_text()):f[x['name']+'-old']=x['old'];f[x['name']+'-new']=x['new']
const=['cdcMinChunkSize','cdcTargetChunkSize','cdcMaxChunkSize','cdcMaskS','cdcMaskL','cdcGearSeed']
main='''package main
import("bytes";"crypto/sha256";"encoding/binary";"fmt";"math";"slices";"os";"encoding/json";"sort")
const (CONSTANTS)
type ingestOptions struct{part int;cuts func(int64)int64}
var ingestAblate struct{noPageCut bool}
'''
runner='''
type cr struct{sha [32]byte;n int}
func chunk(b []byte) ([]cr,int64) {var w pqWalk;w.feed(b);w.finish();var out []cr;for at:=0;at<len(b);{n,_,_:=cdcCutLimited(&w,int64(at),b[at:],0,0);if n==0{n=min(len(b)-at,cdcMaxChunkSize)};if n<1||n>len(b)-at{panic("size")};out=append(out,cr{sha256.Sum256(b[at:at+n]),n});at+=n};return out,w.cuts}
func main(){f:=map[string]string{};b,_:=os.ReadFile(os.Args[1]);if e:=json.Unmarshal(b,&f);e!=nil{panic(e)};var names []string;for x:=range f{if len(x)>4&&x[len(x)-4:]=="-old"{names=append(names,x[:len(x)-4])}};sort.Strings(names);for _,x:=range names{a,e:=os.ReadFile(f[x+"-old"]);if e!=nil{panic(e)};b,e:=os.ReadFile(f[x+"-new"]);if e!=nil{panic(e)};r,i:=chunk(a);s,j:=chunk(b);known:=map[[32]byte]bool{};for _,z:=range r{known[z.sha]=true};n:=0;for _,z:=range s{if !known[z.sha]{n+=z.n}};fmt.Printf("%s old=%d new=%d format=%d/%d unmatched=%d\\n",x,len(r),len(s),i,j,n)}}
'''
with tempfile.TemporaryDirectory(dir='/workspace/scratch/59970b1bf780/zs-native-stage-tmp') as d:
 d=pathlib.Path(d);(d/'paths.json').write_text(json.dumps(f));
 for name,patch in sources.items():
  t=d/'zeros3.go';t.write_bytes(base.read_bytes());
  if patch:subprocess.run(['patch','--fuzz=0',str(t),str(patch)],check=True,stdout=subprocess.DEVNULL)
  s=t.read_text();start=s.index('var gearTable = buildGearTable()');end=s.index('type cdcChunker struct',start);c='\n'.join(re.search(r'^\s*'+k+r'\s*=.*$',s,re.M).group().strip() for k in const);go=main.replace('CONSTANTS',c)+s[start:end]+runner;(d/'scanner.go').write_text(go)
  print('variant',name,hashlib.sha256(go.encode()).hexdigest(),flush=True);subprocess.run(['go','run',str(d/'scanner.go'),str(d/'paths.json')],check=True)
