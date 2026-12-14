from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
key="func (s *Store) ma3278Capture() (roots []ma3278Root, parts []ma3278Part) {"
assert s.count(key)==1
i=s.index(key)
p=s[i:]
at=p.index("\n\tfor _, u := range s.uploads {")
p=p[:at]+"""
    if ma3285ExactReserve.Load(){
        var rows,n int
        for _,u :=range s.uploads{
            if m:=len(u.parts);m>0{rows++;n+=m}
        }
        if rows>0{
            roots = make([]ma3278Root,0,rows)
            parts = make([]ma3278Part,0,n)
        }
    }
"""+p[at:]
s=s[:i]+"var ma3285ExactReserve atomic.Bool\n\n"+p
b.write_text(s)
t=c.read_text()
t=t.replace("func TestMA3278RootCaptureKeepsAllVisibleSessions(t *testing.T) {",
"""func TestMA3285RootCaptureKeepsAllVisibleSessions(t *testing.T) {
    ma3285ExactReserve.Store(true)
    defer ma3285ExactReserve.Store(false)""")
t=t.replace("BenchmarkMA3278CaptureDensity","BenchmarkMA3285CaptureDensity").replace("MA3278 exact current","MA3285 exact current")
t=t.replace("for arm := range 3 {","for _,arm := range []int{0,1,2,3} {")
t=t.replace("ma3278Detach.Store(arm == 1)","ma3278Detach.Store(arm != 0)\nma3285ExactReserve.Store(arm == 2)")
c.write_text(t)
