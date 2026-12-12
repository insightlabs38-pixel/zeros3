from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func rgSourceDigest(');b=s.index('// rgSourceVerified',a)
q=s[a:b]
old='func rgSourceDigest(src []byte) [32]byte {'
assert q.count(old)==1
stock=q[q.index('\tfor _, name := range []string'):q.index('\n\tfset :=')]
q=q.replace(stock,'\tsrc = rgSourceWithoutStamps(src)')
i=s.rindex('// rgSourceDigest',0,a)
section='''// rgSourceWithoutStamps omits the two generated blocks in one sized copy
// when they are present and disjoint. The sequential fallback retains
// the old behavior for incomplete or overlapping markers.
func rgSourceWithoutStamps(src []byte) []byte {
    type cut struct{ start, from, to int }
    cuts := [2]cut{}
    complete := true
    for i, name := range []string{"rgProducerSums", "rgProducerSource"} {
        prefix, suffix := []byte("// BEGIN "+name+"\\n"), []byte("\\n// END "+name)
        x := bytes.Index(src, prefix)
        if x < 0 {
            complete = false
            break
        }
        y := bytes.Index(src[x:], suffix)
        if y < len(prefix) {
            complete = false
            break
        }
        cuts[i] = cut{x, x + len(prefix), x + y}
    }
    if complete {
        if cuts[1].start < cuts[0].start {
            cuts[0], cuts[1] = cuts[1], cuts[0]
        }
        f, l := cuts[0], cuts[1]
        if f.to <= l.start {
            out := make([]byte, 0, len(src)-(f.to-f.from)-(l.to-l.from))
            out = append(out, src[:f.from]...)
            out = append(out, src[f.to:l.from]...)
            return append(out, src[l.to:]...)
        }
    }
'''+stock+'''
    return src
}

'''
p.write_text(s[:i]+section+s[i:a]+q+s[b:])
