from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA691','MA692').replace('Pack691','Pack692')
s=s.replace('read, counts, closePack, packBytes, looseBytes :=','read, exists, counts, probes, closePack, packBytes, looseBytes :=')
s=s.replace('defer func() { testPlanEntry682 = nil }()', '''if mode == "presence" || mode == "presence-live" {
 testPlanExist692=exists
 testPlanTouch692=mode=="presence-live"
 }
 defer func() { testPlanEntry682 = nil; testPlanExist692=nil; testPlanTouch692=false }()''')
s=s.replace('counts[i].Store(0)','counts[i].Store(0)\n probes[i].Store(0)')
s=s.replace('var stats []PlanReuse','var stats []PlanReuse\n used :=make([]int,0,rounds)')
s=s.replace('stats = append(stats, g.pc.st)','stats = append(stats, g.pc.st)\n used=append(used,len(g.pc.used))')
s=s.replace('t.Logf("reuse=%s reads_by_kind=%s", reuse, kindStats)','''byProbe:=map[string]int64{}
 for i:=range probes {if n:=probes[i].Load();n!=0 {byProbe[string(byte(i))]=n}}
 probeStats,e:=json.Marshal(byProbe);mustOK(t,e)
 t.Logf("reuse=%s reads_by_kind=%s probes=%s live=%v", reuse, kindStats,probeStats,used)''')
s=s.replace('*[256]atomic.Int64, func(), int64, int64)', 'func(string)bool,*[256]atomic.Int64, *[256]atomic.Int64,func(), int64, int64)')
s=s.replace('case "migrated":','case "migrated", "presence","presence-live":')
s=s.replace('return f, &hits, func() {','''var tested [256]atomic.Int64
 found:=func(path string)bool{
 name:=filepath.Base(path)
 tested[name[0]].Add(1)
 _,ok:=indexMap[name]
 return ok
 }
 return f,found,&hits,&tested,func() {''')
Path(argv[2]).write_text(s)
