from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func maintMergeSmall(');z=s.index('// The byte mode prices',a);stock=s[a:z]
name='func maintMergeSmall('
compact=stock.replace(name,'func ma2386Compact(').replace('rep *MaintReport) []packUsage {','rep *MaintReport, rolling bool) []packUsage {',1)
b=compact.index('\t\tat := make(map[int32]time.Time')
e=compact.index('\n\t}',b)
post=r'''
        type dated struct{pos int; at time.Time}
        order:=make([]dated,len(us))
        for i,u:=range us {
            order[i].pos=i
            if fi,e:=os.Stat(st.packs[u.idx].path);e==nil {order[i].at=fi.ModTime()}
        }
        slices.SortStableFunc(order,func(a,b dated)int{
            return cmp.Or(a.at.Compare(b.at),cmp.Compare(us[a.pos].ID,us[b.pos].ID))
        })
        best,bestBytes:=0,int64(math.MaxInt64)
        var bytes int64
        for i:=0;i+smallMergeFanIn<=len(order);i++ {
            if i==0||!rolling {
                bytes=0
                for _,d:=range order[i:i+smallMergeFanIn]{bytes+=us[d.pos].Size}
            }else{
                bytes-=us[order[i-1].pos].Size
                bytes+=us[order[i+smallMergeFanIn-1].pos].Size
            }
            if bytes<bestBytes{best,bestBytes=i,bytes}
        }
        for _,d:=range order[best:best+smallMergeFanIn] {
             u:=us[d.pos]
             u.gain=max(u.gain,u.Reclaimable+segPackCost)
             u.optional=true
             sel=append(sel,u)
             rep.SmallMerged++
        }'''
compact=compact[:b]+post+compact[e:]
wrapper=r'''
var ma2386Mode atomic.Uint32

func maintMergeSmall(st *packState,small,sel []packUsage,rep *MaintReport)[]packUsage{
 switch m:=ma2386Mode.Load();m {
 case 1,3:return ma2386Compact(st,small,sel,rep,m==3)
 default:return ma2386Stock(st,small,sel,rep)
 }
}
'''
s=s[:a]+wrapper+stock.replace(name,'func ma2386Stock(')+compact+s[z:]
p.write_text(s)
