from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace("func TestMA3275SignedOffloadedRangeCohort(t *testing.T) {",
"""func TestMA3282DeferredSignedPromotion(t *testing.T) {
    for _,enabled:=range []bool{false,true}{
        t.Run(fmt.Sprint(enabled),func(t *testing.T){
            ma3282DeferredDoor.Store(enabled)
            defer ma3282DeferredDoor.Store(false)
            ma3275SourceCases(t)
        })
    }
}
const ma3275Grouped=true
func ma3275SourceCases(t *testing.T) {""")
s=s.replace("if ma3275Grouped && !defaults {","if ma3275Grouped && (!defaults || ma3282DeferredDoor.Load()) {")
s=s.replace("if ownerN.Load() != 1 || (!defaults && (hedgeN.Load() != want || otherN.Load() != 0)) || (defaults && (hedgeN.Load() < 1 || otherN.Load() < 1)) {",
"""if ownerN.Load() != 1 || ((!defaults || ma3282DeferredDoor.Load()) && (hedgeN.Load() != want || otherN.Load() != 0)) ||
(defaults && !ma3282DeferredDoor.Load() && (hedgeN.Load() < 1 || otherN.Load() < 1)) {""")
k="mustOK(t, read(newReq()))"
assert s.count(k)==1
s=s.replace(k,"""preWarmOther := otherN.Load()
    """+k+"""
    if defaults && ma3282DeferredDoor.Load() && otherN.Load() <= preWarmOther {
        t.Fatal("sequential warm follow-up did not promote after verified spans")
    }""")
s=s.replace('MA3275 exact signed=%d defaults=%v pre-owner=%d owner=%d hedge=%d other=%d bytes=%d", readers+1, defaults, early, ownerN.Load(), hedgeN.Load(), otherN.Load(), rs.stats.HedgeBytes.Load()',
"""MA3282 exact signed=%d defer=%v defaults=%v pre-owner=%d owner=%d hedge=%d before-warm-other=%d after-warm-other=%d bytes=%d", readers+1, ma3282DeferredDoor.Load(), defaults, early, ownerN.Load(), hedgeN.Load(), preWarmOther, otherN.Load(), rs.stats.HedgeBytes.Load()""")
# Distinguish logical hedge accounting from transport ranges and actual
# loopback response body writes, with fixture setup outside counting.
s=s.replace("var ownerN, hedgeN, otherN atomic.Int64", "var ownerN, hedgeN, otherN, originRanges, originWrites atomic.Int64")
s=s.replace("if enabled.Load() && req.Method == \"GET\" {", "tracked := enabled.Load() && req.Method == \"GET\"\nif tracked {")
s=s.replace("if e == nil && a == spec.at-remotePageBytes", "if e==nil && b>=a {originRanges.Add(b-a+1)}\nif e == nil && a == spec.at-remotePageBytes")
s=s.replace("p.ServeHTTP(w, req)", """if tracked {
        c:=&ma3282WriteCounter{ResponseWriter:w}
        p.ServeHTTP(c,req)
        originWrites.Add(c.bytes)
    } else { p.ServeHTTP(w,req) }""")
s=s.replace("preWarmOther := otherN.Load()", "preWarmOther := otherN.Load()\npreWarmRange,preWarmWrites:=originRanges.Load(),originWrites.Load()")
s=s.replace("after-warm-other=%d bytes=%d", "after-warm-other=%d bytes=%d range-before-warm=%d write-before-warm=%d range-final=%d write-final=%d")
s=s.replace("preWarmOther, otherN.Load(), rs.stats.HedgeBytes.Load()", "preWarmOther, otherN.Load(), rs.stats.HedgeBytes.Load(), preWarmRange,preWarmWrites,originRanges.Load(),originWrites.Load()")
s+="""
type ma3282WriteCounter struct{
	http.ResponseWriter
	bytes int64
}
func(c *ma3282WriteCounter) Write(b []byte)(int,error){
    n,e:=c.ResponseWriter.Write(b)
    c.bytes+=int64(n)
    return n,e
}
func(c *ma3282WriteCounter) Unwrap()http.ResponseWriter{return c.ResponseWriter}
"""
assert 'MA3282 exact signed=' in s and 'case <-time.After' in s
b.write_text(s)
