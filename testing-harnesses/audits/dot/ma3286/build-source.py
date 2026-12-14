from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace('case "spread":','case "spread", "unique-spread":')
s=s.replace('''		for i := 0; i < m.chunkCount() && len(offsets) < 16; i++ {
			if m.length(i) >= 12288 {
				off := m.start(i) + 4096
				offsets = append(offsets, off, off)
			}
		}
		if len(offsets) != 16 {
			t.Fatal("spread fixture needs at least eight chunks")
		}''','''        for i:=0;i<m.chunkCount();i++ {
            if m.length(i)<12288{continue}
            off:=m.start(i)+4096
            offsets=append(offsets,off)
            if shape=="spread"{offsets=append(offsets,off)}
            if (shape=="unique-spread" && len(offsets)==8)||len(offsets)==16{break}
        }
        if (shape=="unique-spread" && len(offsets)!=8)||(shape=="spread" && len(offsets)!=16){
            t.Fatal("spread fixture needs at least eight chunks")
        }''')
s=s.replace('if len(all) != 16 || calls.Load() == 0 || wrote.Load() == 0 {','if len(all) != len(offsets) || calls.Load() == 0 || wrote.Load() == 0 {')
assert s.count('shape=="unique-spread"')==2 and 'len(all) != 16' not in s
b.write_text(s)
