import pathlib,re
d=pathlib.Path(__file__).parent;s=pathlib.Path('/tmp/zs-resume/studies/1972/reference.go').read_text()
s=s[s.index('func fmix'):s.index('func check(')]
for a,b in [('fmix','ndvMix1974'),('murmur','ndvHash1974'),('maxHeap','ndvHeap1974'),('maxTheta','ndvMaxTheta1974'),('sketch','ndvSketch1974'),('newSketch','newNDV1974'),('parse','parseNDV1974')]:s=re.sub(r'\b'+a+r'\b',b,s)
(d/'theta-core.txt').write_text(s)
