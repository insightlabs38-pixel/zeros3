#!/usr/bin/env python3
import sys
from pathlib import Path

base=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in {"base","compact","middle","sparse","offset2","offset4","hashed2","hashed4"}

i=base.index("func coverPackDict(")
j=base.index("\nconst (",i)
func=ref=base[i:j]
def sub(a,b):
    global func
    assert func.count(a)==1,a
    func=func.replace(a,b)

if mode=="compact":
    sub('n := 0','if len(recs) > 255 { return coverPackDict(recs,budget) }\n\tn := 0')
    sub('make([]uint16, 1<<hbits) // records','make([]uint8, 1<<hbits) // records')
    sub('make([]uint16, 1<<hbits) // last','make([]uint8, 1<<hbits) // last')
    sub('last[h] != uint16(ri+1)','last[h] != uint8(ri+1)')
    sub('last[h] = uint16(ri + 1)','last[h] = uint8(ri + 1)')
    sub('clear(seg)','''clear(seg)
	// At most three of the 1,018 d-mer positions, before eviction, can
	// have counts above 255. Keep those counts exact without a wide table.
	var excess [3]struct { key uint32; n int }
	var nExcess int''')
    sub('seg[h]++','''if seg[h] < 255 {
					seg[h]++
				} else {
					j := 0
					for j < nExcess && excess[j].key != h { j++ }
					if j == nExcess {
						excess[j].key, excess[j].n = h, 0
						nExcess++
					}
					excess[j].n++
				}''')
    sub('if seg[o]--; seg[o] == 0 {','''if seg[o] < 255 {
						seg[o]--
					} else {
						j := 0
						for j < nExcess && excess[j].key != o { j++ }
						if j == nExcess {
							seg[o]--
						} else if excess[j].n--; excess[j].n == 0 {
							nExcess--
							excess[j] = excess[nExcess]
						}
					}
					if seg[o] == 0 {''')
    sub('if at < 0 {','nExcess = 0\n\t\t\tif at < 0 {')
elif mode=="middle":
    sub('n := 0','if len(recs) > 255 { return coverPackDict(recs,budget) }\n\tn := 0')
    sub('make([]uint16, 1<<hbits) // records','make([]uint8, 1<<hbits) // records')
elif mode=="sparse":
    sub('make([]uint16, 1<<hbits) // records','make(map[uint32]uint16) // records')
    sub('make([]uint16, 1<<hbits) // last','make(map[uint32]uint16) // last')
    sub('seg[hash(buf[i:])] = 0','delete(seg, hash(buf[i:]))')
    sub('freq[hash(s[i:])] = 0','delete(freq, hash(s[i:]))')
    sub('score -= uint64(freq[o])','score -= uint64(freq[o]); delete(seg,o)')
elif mode.startswith("offset"):
    sub('i++ {\n\t\t\tif h := hash(r[i:]);','i+='+mode[-1]+' {\n\t\t\tif h := hash(r[i:]);')
elif mode.startswith("hashed"):
    sub('if h := hash(r[i:]); last[h]', 'if h := hash(r[i:]); h&'+str(int(mode[-1])-1)+'==0 && last[h]')

# Train with the same budget, selection, and screening pipeline in all arms.
def select(src,fn):
    i=src.index('func selectNativeDict(')
    j=src.index('\n// ',i)
    s=src[i:j]
    return s.replace('func selectNativeDict(', 'func select'+fn+'193(').replace(':= coverPackDict(',':= cover'+fn+'193(')
if len(sys.argv)==4 and sys.argv[3]=='study':
    print(func.replace('func coverPackDict(', 'func cover'+mode+'193('))
    print(select(base,mode))
else:
    # Above 255 (zero also means unseen), use precisely the current code.
    if mode in {'compact','middle'}:
        func=func.replace('return coverPackDict(recs,budget)', 'return coverPackDictWide193(recs,budget)')
        func+=ref.replace('func coverPackDict(', 'func coverPackDictWide193(')
    print(base[:i]+func+base[j:],end='')
