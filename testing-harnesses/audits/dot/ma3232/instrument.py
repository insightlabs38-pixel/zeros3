from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index("func ma3227New(");hi=s.index("func TestMA3227CapturedSnapshot(",lo)
g=s[lo:hi].replace("func ma3227New(","func ma3232New(",1)
needle='''		if s.buckets[bucket] == nil {
			return false
		}
		for _, u := range s.uploads {'''
assert g.count(needle)==1
g=g.replace(needle,'''		if s.buckets[bucket] == nil {
			return false
		}
        if len(s.buckets)==1 {
            // A sizing hint only. Still validate each actual row and
            // account for all lengths while holding the snapshot lock.
            const headerBytes=int(unsafe.Sizeof(ma3227Header{}))
            capHint:=min(len(s.uploads), budget/headerBytes)
            if capHint>cap(headers){headers=make([]ma3227Header,0,capHint)}
        }
		for _, u := range s.uploads {''')
b.write_text('package main\nimport ("cmp";"slices";"strings";"time";"unsafe")\n'+g)
