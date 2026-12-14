from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA3263","MA3266").replace("ma3263WaitFor","ma3266WaitFor")
s="\n".join(l for l in s.splitlines() if "ma3263Share.Store" not in l and "ma3263Joined.Store" not in l)+"\n"
old="ma3263Joined.Load() == readers-1 && r.stats.Hedges.Load() == 1"
assert s.count(old)==1
s=s.replace(old,"r.stats.Hedges.Load() == 1")
k='\t\t\to.release(page)'
assert s.count(k)==1
s=s.replace(k,"""            // Give the already-waiting cohort time to join the held
            // request; this is a correctness barrier, not a timed comparison.
            time.Sleep(150*time.Millisecond)
"""+k)
i=s.index("\t\t\tif !fail && r.stats.HedgeWins")
s=s[:i]+'''            if !fail {
                r.mu.Lock()
                pg:=r.pages[remotePageKey{key:df98Key,idx:page/remotePageBytes}]
                unpublished:=pg!=nil&&!closedChan(pg.ready)
                r.mu.Unlock()
                if !unpublished{t.Fatal("hedge published the original owner's cached page")}
            }
'''+s[i:]
s=s.replace("joined=%d upstream=%d bytes=%d failure=%v","upstream=%d bytes=%d failure=%v").replace("readers, ma3263Joined.Load(), o.gets.Load()","readers, o.gets.Load()")
assert "ma3263" not in s
b.write_text(s)
