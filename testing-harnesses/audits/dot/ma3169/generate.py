import subprocess, sys
from pathlib import Path
owner, pressure, out = map(Path, sys.argv[1:])
def swap(src, a, b):
    if src.count(a) != 1:
        raise SystemExit(f"ambiguous pinned marker {a}: {src.count(a)}")
    return src.replace(a,b)
s=owner.read_text()
p=s.index("func (g *rgGraph) warmVerify(")
q=s.index("const rgIndexScratchBytes",p)
section=s[p:q]
section=swap(section,"\t\tg.preRank[v] = cands\n","""        g.preRank[v] = cands
        if len(cands)==0{ma3169Ranks[0].Add(1)} else if len(cands)<=g.pol.Candidates{ma3169Ranks[1].Add(1)}else{ma3169Ranks[2].Add(1)}
""")
section=swap(section,"\tlocs := g.pol.Locality\n\n\tres :=","""    locs := g.pol.Locality
    pass:=0
    if need==nil{pass=1}
    ma3169Pass[pass].Add(1)
    ma3169Bases[pass].Add(int64(len(bases)))
    res :=""")
section=swap(section,"\t\t\tops := x.Match(target)","""            ops := x.Match(target)
            ma3169Estimate.Add(1)
            ma3169EstimateCap.Add(int64(cap(ops)))""")
section=swap(section,"\t\t\t\ttri[i][k*len(locs)+l] = ops","""                lane:=0
                if loc!=0{lane=1}
                ma3169Trials[pass][lane].Add(1)
                if len(ops)>0{ma3169Nonempty[pass][lane].Add(1)}
                ma3169Cap[pass][lane].Add(int64(cap(ops)))
                tri[i][k*len(locs)+l] = ops""")
s=s[:p]+'''var ma3169Pass,ma3169Bases [2]atomic.Int64
var ma3169Ranks [3]atomic.Int64
var ma3169Estimate,ma3169EstimateCap atomic.Int64
var ma3169Trials,ma3169Nonempty,ma3169Cap [2][2]atomic.Int64
'''+section+s[q:]
(out/'zeros3.go').write_text(s)
t=pressure.read_text()
a=t.index("\tma3123Mode.Store")
b=t.index("\tdone, settled",a)
t=t[:a]+t[b:]
t=t.replace("arm < 0 || arm > 1","arm != 0").replace("TestMA3148NPMPressure","TestMA3169WarmCoverage")
a=t.index('\tt.Logf("MA3148_RESULT')
t=t[:a]+'''    if rep.Applied != 31 || rep.Written != 481114 || fmt.Sprintf("%x",outcome)!="92e2a9c078eac92e16eaf368bcae85ef6876323a68611e30a4646dcb818cacd9"{t.Fatal("baseline output changed",rep.Applied,rep.Written,outcome)}
    t.Logf("MA3169 exact reopened optimizer output %x",outcome)
    t.Logf("MA3169 ranks_empty=%d ranks_short=%d ranks_long=%d estimate_programs=%d estimate_slots=%d",ma3169Ranks[0].Load(),ma3169Ranks[1].Load(),ma3169Ranks[2].Load(),ma3169Estimate.Load(),ma3169EstimateCap.Load())
    for pass:=0;pass<2;pass++ {
        t.Logf("MA3169 pass=%d blocks=%d bases=%d",pass+1,ma3169Pass[pass].Load(),ma3169Bases[pass].Load())
        for lane:=0;lane<2;lane++{
            t.Logf("MA3169 pass=%d nonzero_locality=%t trials=%d nonempty=%d descriptor_slots=%d",pass+1,lane==1,ma3169Trials[pass][lane].Load(),ma3169Nonempty[pass][lane].Load(),ma3169Cap[pass][lane].Load())
        }
    }
    t.Logf("MA3169 diagnostic resource budget cpu=%s wall=%s sampled_objects=%d sampled_go=%d cumulative_alloc=%d",cycles,wall,peakObjects.Load(),peakGo.Load(),after.TotalAlloc-before.TotalAlloc)
}
'''
(out/'audit_warm_coverage_test.go').write_text(t)
