#!/usr/bin/env python3
"""Make exact bounded-search alternatives from the tested DF37 source."""
from pathlib import Path
import hashlib,sys

src, mode, dst=sys.argv[1:]
data=Path(src).read_bytes()
assert hashlib.sha256(data).hexdigest()=='24a0756aa5f1af7bba90a06d34e568363ca84052a280a5da12542ac1ceabdad1'
s=data.decode()
opts=set(mode.split('+'))
assert opts <= {'stock','prefix','frontier','shift','trace','inline'}

def sub(old,new,expected=1):
    global s
    assert s.count(old)==expected,(s.count(old),old)
    s=s.replace(old,new)

if 'prefix' in opts or 'inline' in opts:
    sub('''		maxc, maxChain, frontier, nice := prof.MaxCand, prof.MaxChain, prof.Frontier, prof.Nice
		for steps''','''		maxc, maxChain, frontier, nice := prof.MaxCand, prof.MaxChain, prof.Frontier, prof.Nice
		var first uint64
		if capLen >= 8 {
			first = binary.LittleEndian.Uint64(plain[pos:])
		}
		for steps''')
    sub('''				l := repIRmatchLen(plain, qa, pos, capLen)
				work +=''','''				l := lr23MatchPrefix(plain, qa, pos, capLen, first)
				work +=''')
    sub('''work := w.work
	minPos := max(w.base, pos-32768)''','''work := w.work
	var firstWord uint64
	if capLen >= 8 {
		firstWord = binary.LittleEndian.Uint64(plain[pos:])
	}
	minPos := max(w.base, pos-32768)''')
    sub('''		length := repIRmatchLen(plain, at, pos, capLen)
		work +=''','''		length := lr23MatchPrefix(plain, at, pos, capLen, firstWord)
		work +=''')
    s += '''
// lr23MatchPrefix reuses the query's first eight bytes across candidates.
// The first differing byte and exact admitted length/charge are unchanged.
func lr23MatchPrefix(p []byte, q, pos, n int, first uint64) int {
	if n < 8 {
		return repIRmatchLen(p, q, pos, n)
	}
	if x := binary.LittleEndian.Uint64(p[q:]) ^ first; x != 0 {
		return bits.TrailingZeros64(x) / 8
	}
	return 8 + repIRmatchLen(p, q+8, pos+8, n-8)
}
'''
if 'inline' in opts:
    sub('''				l := lr23MatchPrefix(plain, qa, pos, capLen, first)
''','''				var l int
				if capLen < 8 {
					l = repIRmatchLen(plain, qa, pos, capLen)
				} else if x := binary.LittleEndian.Uint64(plain[qa:]) ^ first; x != 0 {
					l = bits.TrailingZeros64(x) / 8
				} else {
					l = 8 + repIRmatchLen(plain, qa+8, pos+8, capLen-8)
				}
''')
    sub('''		length := lr23MatchPrefix(plain, at, pos, capLen, firstWord)
''','''		var length int
		if capLen < 8 {
			length = repIRmatchLen(plain, at, pos, capLen)
		} else if x := binary.LittleEndian.Uint64(plain[at:]) ^ firstWord; x != 0 {
			length = bits.TrailingZeros64(x) / 8
		} else {
			length = 8 + repIRmatchLen(plain, at+8, pos+8, capLen-8)
		}
''')
    s=s[:s.index('\n// lr23MatchPrefix reuses')]
if 'frontier' in opts:
    sub('''		maxc, maxChain, frontier, nice := prof.MaxCand, prof.MaxChain, prof.Frontier, prof.Nice''','''		maxc, maxChain, frontier, nice := prof.MaxCand, prof.MaxChain, prof.Frontier, prof.Nice
		var frontierByte byte''')
    sub('''plain[qa+lmax] != plain[pos+lmax]''','''plain[qa+lmax] != frontierByte''')
    sub('''					if l > lmax {
						lmax = l
					}
					if !frontier''','''					if l > lmax {
						lmax = l
						if frontier && lmax < capLen {
							frontierByte = plain[pos+lmax]
						}
					}
					if !frontier''')
    sub('''	lmax := 0
	work := w.work''','''	lmax := 0
	var frontierByte byte
	work := w.work''')
    sub('''plain[at+lmax] != plain[pos+lmax]''','''plain[at+lmax] != frontierByte''')
    sub('''		lmax = max(lmax, length)
		if !prof.Frontier''','''		if length > lmax {
			lmax = length
			if prof.Frontier && lmax < capLen {
				frontierByte = plain[pos+lmax]
			}
		}
		if !prof.Frontier''')
if 'shift' in opts or 'trace' in opts:
    if 'prefix' in opts or 'inline' in opts:raise SystemExit("isolate the views first")
    sub('''	dense     *repIRdenseChain
}''','''	dense     *repIRdenseChain
	lr23      [64]lr23MatchMemory
}''')
    sub('''	w.ent[0].valid, w.ent[1].valid = false, false
	w.base''','''	w.ent[0].valid, w.ent[1].valid = false, false
	clear(w.lr23[:]) // matcher-owned history must not cross pooled units
	w.base''')
    sub('repIRmatchLen(plain, qa, pos, capLen)','w.lr23Length(plain, qa, pos, capLen)')
    sub('repIRmatchLen(plain, at, pos, capLen)','w.lr23Length(plain, at, pos, capLen)')
    s += '''
type lr23MatchMemory struct {
	pos, distance int
	n, cap int
}

func (w *repIRwindow) lr23Length(plain []byte, q, pos, capLen int) int {
	d := pos - q
	ptr := &w.lr23[uint(d)&63]
	step := pos - ptr.pos
	known := 0
	exact := false
	if ptr.distance == d && step >= 0 && step <= ptr.n {
		known = min(capLen, ptr.n-step)
		exact = known == capLen || ptr.n < ptr.cap
	}
'''
    if 'trace' in opts:
        s += '''
	n := repIRmatchLen(plain, q, pos, capLen)
	lr23ObsTotal++
	lr23ObsByLen[n]++
	if exact {
		if n != known {
			panic("exact same-diagonal oracle disagrees")
		}
		lr23ObsExact++
	} else if known >= 8 {
		lr23ObsMatched8++
	}
	if ptr.distance == d && step < 0 {
		lr23ObsBack++
	}
	*ptr = lr23MatchMemory{pos,d,n,capLen}
	return n
}

var lr23ObsTotal, lr23ObsExact, lr23ObsMatched8, lr23ObsBack int64
var lr23ObsByLen [259]int64
'''
    else:
        s += '''
	var n int
	switch {
	case exact:
		n = known
	case known >= 8:
		n = known + repIRmatchLen(plain, q+known, pos+known, capLen-known)
	default:
		n = repIRmatchLen(plain, q, pos, capLen)
	}
	*ptr = lr23MatchMemory{pos,d,n,capLen}
	return n
}
'''
Path(dst).write_text(s)
