"""Derive controlled physical diagnosis from the native MA4076 witness."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text().replace("4076","4104")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put('"path/filepath"','"path/filepath"\n"strings"')
put('[]string{"smol","pythia","olmo"}','[]string{"smol","pythia","olmo"}')
put('[]string{"cdc","stock-no-zn7","stock"}','[]string{"cdc","mixed","archive","mixed-joint","mixed-no-rep","mixed-no-delta"}')
put('l.reclaim()\n\t\t\t\t\tvar rep OptimizeReport',
    'l.reclaim()\n                    ma4104Layout(t,d,"before")\n\t\t\t\t\tvar rep OptimizeReport')
put('p:=df110ZN7Policy(mode=="stock-no-zn7")',
    '''p:=df110ZN7Policy(false)
                        switch mode{
                        case "archive":p.Profile="archive"
                        case "mixed-joint":p.JointPlacement=true
                        case "mixed-no-rep":p.AllowRep=false
                        case "mixed-no-delta":p.AllowDelta=false
                        }''')
put('l.verifyOK("fresh reopened training holdout")',
    '''l.verifyOK("fresh reopened training holdout")
                    ma4104Layout(t,d,"after")
                    t.Logf("MA4104 price family=%s lane=%s cdc=%d current=%d planned=%d layout=%d writes=%d read_weight=%v whole_weight=%v desired_reps=%d desired_deltas=%d current_sparse=%v planned_sparse=%v current_whole=%v planned_whole=%v current_objective=%v planned_objective=%v",
                        family,mode,rep.CDCOnly.Bytes,rep.Current.Bytes,rep.Planned.Bytes,rep.Planned.LayoutBytes,
                        rep.Written,rep.ReadWeight,rep.WholeWeight,rep.Planned.Reps,rep.Planned.Deltas,
                        rep.Current.SparseUS,rep.Planned.SparseUS,rep.Current.WholeUS,rep.Planned.WholeUS,rep.Current.Objective,rep.Planned.Objective)
                    for _,ch:=range rep.Changes{
                        t.Logf("MA4104 change family=%s lane=%s from=%s to=%s depth=%d state=%s bases=%d",
                        family,mode,ch.From,ch.To,ch.Depth,ch.Status,len(ch.Bases))
                    }
                    for _,v:=range versions {
                        rec,e:=l.s.authLoad(sha256.Sum256(v))
                        mustOK(t,e)
                        if rec!=nil{
                           codec:=-1
                           if rec.Root!=nil{
                               k,_,e:=l.s.repTopCodec(rec.Root)
                               mustOK(t,e)
                               codec=int(k)
                           }
                           t.Logf("MA4104 durable family=%s lane=%s form=%d codec=%d pieces=%d",
                               family,mode,rec.Form,codec,len(rec.Pieces))
                        }
                    }''')
put('if mode!="stock"&&(opts!=0||containers!=0){t.Fatal("negative control had ZN7")}',
    'if mode=="cdc"&&(opts!=0||containers!=0){t.Fatal("negative control had ZN7")}')
s+="""
func ma4104Layout(t *testing.T,dir,phase string){
    t.Helper()
    stats:=map[string][3]int64{}
    err:=filepath.WalkDir(dir,func(path string,d fs.DirEntry,err error)error{
        if err!=nil{return err}
        if path==filepath.Join(dir,"tmp"){return filepath.SkipDir}
        if d.IsDir(){return nil}
        rel,err:=filepath.Rel(dir,path)
        if err!=nil{return err}
        parts:=strings.Split(rel,string(os.PathSeparator))
        name:=parts[0]
        if len(parts)==1{name="root:"+name}
        st,err:=d.Info()
        if err!=nil{return err}
        if st.Mode().IsRegular(){
            a:=stats[name]
            a[0]+=st.Size()
            a[1]+=int64(st.Sys().(*syscall.Stat_t).Blocks)*512
            a[2]++
            stats[name]=a
        }
        return nil
    })
    mustOK(t,err)
    raw,err:=json.Marshal(stats)
    mustOK(t,err)
    t.Logf("MA4104 block breakdown phase=%s %s",phase,raw)
}
"""
Path(sys.argv[2]).write_text(s)
