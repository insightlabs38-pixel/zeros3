from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3199/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
sub('var ma3197ShadowHits atomic.Int64','''var ma3197ShadowHits atomic.Int64
var ma3200RouteHints atomic.Bool
var ma3200PresenceHits,ma3200BaseJobs atomic.Int64

func ma3200EntryPresent(path string)bool{
    if ma3200RouteHints.Load(){
        if pack:=ma3197Shadow.Load();pack!=nil&&filepath.Dir(path)==pack.directory{
            if _,ok:=pack.rows[filepath.Base(path)];ok{ma3200PresenceHits.Add(1);return true}
        }
    }
    _,err:=os.Stat(path)
    return err==nil
}''')
sub("if _, err := os.Stat(g.pc.path('D', g.shortlistKey(v, cands))); err == nil {","if ma3200EntryPresent(g.pc.path('D', g.shortlistKey(v,cands))) {")
sub("\t_, err := os.Stat(g.pc.path('P', k))\n\treturn err == nil","\treturn ma3200EntryPresent(g.pc.path('P', k))")
sub('''func (g *rgGraph) warmPass(m *authMigrator, prm dwDcoreParams, tables *dwDcoreTables, bases []int32, need, trial map[int32][]int32) {
	locs''','''func (g *rgGraph) warmPass(m *authMigrator, prm dwDcoreParams, tables *dwDcoreTables, bases []int32, need, trial map[int32][]int32) {
    ma3200BaseJobs.Add(int64(len(bases)))
    locs''')
b.write_text(s)
