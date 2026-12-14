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
assert 'MA3282 exact signed=' in s and 'case <-time.After' in s
b.write_text(s)
