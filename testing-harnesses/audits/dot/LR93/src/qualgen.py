import sys
from pathlib import Path
p=Path(sys.argv[1]); s=p.read_text()
i=s.index('func coverPackDict(')
start='func coverPackDict(recs [][]byte, budget int) []byte {'
assert s[i:].startswith(start)
common='''func coverPackDict(recs [][]byte, budget int) []byte {
	// Document frequency is at most the number of sampled records. A
	// segment can still contain over 255 occurrences of the same d-mer.
	if budget > packDictMaxBytes && len(recs) <= 255 {
		return coverPackDictCount193[uint8](recs, budget)
	}
	return coverPackDictCount193[uint16](recs, budget)
}

func coverPackDictCount193[C uint8 | uint16](recs [][]byte, budget int) []byte {'''
end=s.index('\nconst (', i)
r=s[i:end]
assert r.count('freq := make([]uint16, 1<<hbits)')==1
r=r.replace(start,common).replace('freq := make([]uint16, 1<<hbits)','freq := make([]C, 1<<hbits)')
sys.stdout.write(s[:i]+r+s[end:])
