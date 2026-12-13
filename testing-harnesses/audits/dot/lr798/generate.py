from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='func TestLR796SparseArchiveSchedules('
assert s.count(a)==1
s=s.replace(a,'func TestLR798PairedVerificationPlanningAndReads(')
s=s.replace('"os"','"os"\n"runtime"\n"time"')
a='rotations := lane.orders'
s=s.replace(a,'''if lane.name!="rotated-2"&&lane.name!="aligned-control"{continue}
		rotations := lane.orders''')
a=s.index('\t\t\tnoReuse :=')
b=s.index('\n\t\t})',a)
s=s[:a]+'''			noReuse:=planWhole(tbl,members,at,0)
			cost:=make([]int64,tbl.len())
			view:=s.packSnap()
			for i,d:=range tbl.keys{
				cost[i]=tbl.lens[i]
				if l,ok:=s.packLookup(d);ok {cost[i]=int64(l.stored)+view.locEntry(d,l).recHdr()}
			}
			size:=func(p *wholePlan)int64 {var n int64;for _,k:=range p.reads{n+=cost[k]};return n}
			budget:=int64(64<<20)
			baseline:=func()*wholePlan {return planWhole(tbl,members,at,budget)}
			choose:=func()(*wholePlan,bool) {
				p:=baseline()
				if len(p.reads)*100<tbl.len()*105{return p,false}
				m,c,_,_,_,ok:=lr796Sparse(members[0].refs,members[1].refs,cost,1<<17)
				if !ok{return p,false}
				q:=lr794SamePolicy(tbl,m,c,budget)
				if len(q.reads)<=len(p.reads)&&size(q)*10<=size(p)*9{return q,true}
				return p,false
			}
			for _,mode:=range []string{"stock","guarded"}{
				p:=baseline();if mode=="guarded"{p,_=choose()}
				s.runWhole(tbl,members,p,2,func(j int,kind,detail string){t.Errorf("warmup %s: %d %s %s",mode,j,kind,detail)})
			}
			for i:=0;i<6;i++{
				order:=[]string{"stock","guarded"}
				if i%2==1{order[0],order[1]=order[1],order[0]}
				for _,mode:=range order{
					var a,b runtime.MemStats
					runtime.ReadMemStats(&a)
					start:=time.Now()
					var p *wholePlan
					chosen:=false
					if mode=="guarded"{p,chosen=choose()}else{p=baseline()}
					planned:=time.Since(start)
					s.runWhole(tbl,members,p,2,func(j int,kind,detail string){t.Errorf("%s: member %d %s %s",mode,j,kind,detail)})
					total:=time.Since(start)
					runtime.ReadMemStats(&b)
					if p.peak>budget||len(p.seqM)!=len(noReuse.seqM){t.Fatal("invalid schedule",mode)}
					t.Logf("LR798 %s pair=%d policy=%s aligned=%v reads=%d stored_est=%d plan_ns=%d pass_ns=%d allocated=%d",lane.name,i,mode,chosen,len(p.reads),size(p),planned.Nanoseconds(),total.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
				}
			}'''+s[b:]
Path(sys.argv[2]).write_text(s)
