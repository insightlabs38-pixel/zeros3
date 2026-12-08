from pathlib import Path
import sys,hashlib
raw=Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(raw).hexdigest()=='72ad4a76b95ae7e815bf71ca6b38a25654bf82ffce428a385dfdd9b8e6016e5d'
s=raw.decode()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
edit('''type tierBucketIndex620 struct {
	byPrefix map[string]tier
	lengths  []int
}''','''type tierBucketIndex620 struct {
	byPrefix map[string]tier
	lengths  []int
	stem     string
}''')
edit('''		b.lengths = slices.Compact(b.lengths)
		slices.Reverse(b.lengths)
	}
	return x
}''','''		b.lengths = slices.Compact(b.lengths)
		slices.Reverse(b.lengths)
		// With many distinct lengths, one shared byte-prefix check can
		// rule out all non-empty prefixes without hashing each length.
		if len(b.lengths) > 16 {
			have := false
			for p := range b.byPrefix {
				if p == "" {
					continue
				}
				if !have {
					b.stem, have = p, true
					continue
				}
				j := 0
				for j < min(len(b.stem), len(p)) && b.stem[j] == p[j] {
					j++
				}
				b.stem = b.stem[:j]
				if j < 2 {
					b.stem = ""
					break
				}
			}
		}
	}
	return x
}''')
edit('''	if b := x.buckets[bucket]; b != nil {
		for _, n := range b.lengths {''','''	if b := x.buckets[bucket]; b != nil {
		if b.stem != "" && !strings.HasPrefix(key, b.stem) {
			if t, ok := b.byPrefix[""]; ok {
				return t
			}
			return x.fallback
		}
		for _, n := range b.lengths {''')
Path(sys.argv[2]).write_text(s)
