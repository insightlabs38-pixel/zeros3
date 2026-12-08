from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('TestLR306NativeSelectiveCold','TestLR307NativeRawHotSelective').replace('LR306_REVERSE','LR307_REVERSE').replace('LR306 family=','LR307 family=')
s=s.replace('[]string{"raw", "selective-cold", "cold-reference"}','[]string{"raw", "selective-cold", "selective-raw-hot"}')
s=s.replace('''						if m == "cold-reference" {
							tierMustSet(t, dir, "current", "source", "", "cold")
						}
''','')
a='rebalanceOptions{Apply: true, TargetBytes: 4 << 20, Compress: true}'
assert s.count(a)==1
s=s.replace(a,'rebalanceOptions{Apply: true, TargetBytes: 4 << 20, Compress: true, keepHotRaw307: m == "selective-raw-hot"}')
a='\tcodecs [16]int64'
if a not in s: a='\tcodecs [16]int64'
assert a in s
s=s.replace(a,a+'\n\thotRaw, hotCompressed int64',1)
a='\t\t\tf.codecs[r.codec]++'
assert s.count(a)==1
s=s.replace(a,a+''' 
			if p.t == tierHot {
				if r.codec == packCodecRaw {f.hotRaw++} else {f.hotCompressed++}
			}''')
a='''					full, cFull := lr306Latency(t, s, requests, false)'''
assert s.count(a)==1
s=s.replace(a,'''					if m=="selective-raw-hot" && f.hotCompressed!=0 {
						t.Fatalf("fresh raw-hot fixture recompressed %d hot rows",f.hotCompressed)
					}
'''+a)
s=s.replace('coldB=%d hotLogical=', 'coldB=%d hotRaw=%d hotCompressed=%d hotLogical=').replace('f.pack[tierCold], applied.LogicalBytesByTarget', 'f.pack[tierCold], f.hotRaw, f.hotCompressed, applied.LogicalBytesByTarget')
Path(sys.argv[2]).write_text(s)
