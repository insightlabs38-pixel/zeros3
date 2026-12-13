from pathlib import Path
import sys
src,arm,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index("func TestMA2768BoundaryRepresentation")
b=s.index("func TestMA2768NativeLocatorProbes",a)
s=s[:a]+s[b:]
a=s.index("\truns := 0")
b=s.index("\tbatch :=",a)
if arm=="owner":
 v="\truns := 0\n"
elif arm=="compact":
 v="""	runs := 0
	for _, x := range st.levels {
		if x.run != nil && x.run.run.bucketBlocks != nil { runs++ }
	}
	if runs == 0 { t.Fatal("no validated run used compact bounds") }
"""
else:
 raise ValueError(arm)
s=s[:a]+v+s[b:]
a=s.index("\tbatch :=")
s=s[:a]+"""	var authentic []byte
	if input := os.Getenv("MA2777_SAMPLE_ARCHIVES"); input != "" {
		authentic = ma2777SourceCorpus(t,input)
		if len(authentic) != n*64 { t.Fatal("wrong corpus count") }
	}
"""+s[a:]
x="probes[i] = sha256.Sum256(df63Body(rng.Intn(n), 64))"
assert s.count(x)==1
s=s.replace(x,"""at := rng.Intn(n)
				p := df63Body(at,64)
				if authentic != nil { p = authentic[at*64:at*64+64] }
				probes[i] = sha256.Sum256(p)""")
b=s.rindex("\n}")
s=s[:b]+"\n\tma2777ReadSamples(t,s,authentic,n)\n"+s[b:]
s=s.replace("TestMA2768NativeLocatorProbes","TestMA2777NativeLocatorProbes").replace("MA2768 shape=","MA2777 shape=").replace('os.Getenv("MA2768_LAYOUT")','os.Getenv("MA2777_LABEL")')
assert "ma2768CompactBoundaries" not in s
Path(dst).write_text(s)
