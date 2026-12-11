from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1398/src/zeros3.go').read_text()
for a in ('var ma1398Use atomic.Bool\n','var ma1398Track atomic.Bool\n','var ma1398Opens atomic.Int64\n','\n if ma1398Track.Load(){ma1398Opens.Add(1)}\n','&&ma1398Use.Load()'):
 assert s.count(a)==1,a
 s=s.replace(a,'')
s=s.replace('ma1398ReadLocal','stageLocalReads').replace('ma1398Worker','stageWorker')
assert 'ma1398' not in s
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1398/src/ma1398_stage_fds_test.go').read_text().replace('MA1398','MA1400').replace('StageFDReuse','StageFDOwnership')
for a in ('"runtime"\n','"time"\n','defer ma1398Use.Store(false)','defer ma1398Track.Store(false)'):
 assert t.count(a)==1,a
 t=t.replace(a,'')
t=t.replace('"path/filepath"','"path/filepath"\n"os"\n"strings"')
t=t.replace('for pair := range 6 {','for pair := range 2 {')
t=t.replace('ma1398Use.Store(mode == 1)','t.Setenv("ZEROS3_MAINT_WORKERS",fmt.Sprint(mode+1))')
i=t.index('ma1398Opens.Store(0)')
j=t.index('mustOK(t, e)',i)
repack=[l for l in t[i:j].splitlines() if 'r, e := repackStore' in l]
assert len(repack)==1
t=t[:i]+repack[0].lstrip()+'''
        handles,he:=os.ReadDir("/proc/self/fd")
        mustOK(t,he)
        for _,handle:=range handles{
           name,he:=os.Readlink(filepath.Join("/proc/self/fd",handle.Name()))
           if he==nil&&strings.HasPrefix(name,dir+string(filepath.Separator))&&strings.Contains(name,"/packs/"){
               t.Fatal("offline staging file descriptor leaked",name)
           }
        }
'''+t[j:]
i=t.index('t.Logf("MA1400 many=')
j=t.index('\n',i)
t=t[:i]+'''t.Logf("MA1400 many=%t workers=%d pair=%d copied=%d",many,mode+1,pair,r.RecordsCopied)'''+t[j:]
assert 'ma1398' not in t
(p/'src/ma1400_stage_fd_ownership_linux_test.go').write_text(t)
