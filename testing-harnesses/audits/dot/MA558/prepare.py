#!/usr/bin/env python3
from pathlib import Path
import difflib,sys
a=Path(sys.argv[1]).read_text()
st=a.index('func (x *rsIndex) rank(')
end=a.index('func (c *rsCand) weight',st)
rank=a[st:end]
old=rank[rank.index('\tvar out []rsCand'):rank.index('\tslices.SortFunc(out')]
new='''	var out []rsCand
	if len(short) >= 5 && len(short) <= 48 && len(tf) >= 16 && len(tf) <= 4096 {
		out = x.rankCoverageHybrid(short, tf, lt, pl, size, share)
	} else {
'''+''.join('\t'+s if s.strip() else s for s in old.splitlines(keepends=True)[1:])+'''	}
'''
helper='''// rankCoverageHybrid enumerates the same ordered candidate/feature pairs
// through small posting lists rather than independently looking them up.
// The caller caps the temporary word slab to 24 KiB.
func (x *rsIndex) rankCoverageHybrid(short []int32, tf []rsFeat, lt uint8, pl [][]int32, size int64, share []int32) []rsCand {
	stride := (len(tf)+63)/64
	block := make([]uint64, len(short)*stride)
	var local [48]rsCand
	cs := local[:len(short)]
	for j, u := range short {
		l := max(lt, x.lvl[u])
		at := j*stride
		cs[j] = rsCand{u:u, lvl:l, w:int64(1)<<l, share:share, bits:block[at:at+stride:at+stride]}
	}
	mark := func(j,i int) {
		c := &cs[j]
		if tf[i].lvl >= c.lvl {
			c.bits[i/64] |= 1 << (i%64)
			c.cov += c.weight(i)
		}
	}
	for i, ps := range pl {
		switch {
		case len(ps) <= 4:
			for k,u := range ps {
                if k>0 && ps[k-1]==u { continue }
				if j,ok := slices.BinarySearch(short,u);ok {
					mark(j,i)
				}
			}
		case len(ps) <= 2*len(short):
			j, k := 0,0
			for j<len(short) && k<len(ps) {
				switch u,v:=short[j],ps[k]; {
				case u<v:
					j++
				case v<u:
					k++
				default:
					mark(j,i)
					j++
					k++
				}
			}
		default:
			for j,c := range cs {
				if tf[i].lvl >= c.lvl && rsHolds(ps,c.u) {
					mark(j,i)
				}
			}
		}
	}
	var out []rsCand
	for _, c := range cs {
		c.cov = min(c.cov,size)
		if c.cov > 0 {
			out = append(out,c)
		}
	}
	return out
}

'''
assert old
b=a[:st]+rank.replace(old,new)+helper+a[end:]
Path(sys.argv[2]).write_text(b)
if len(sys.argv)>3:
 Path(sys.argv[3]).write_text('package main\n\nimport ("cmp"; "slices")\n\n'+rank.replace('func (x *rsIndex) rank(', 'func (x *rsIndex) ma558RankOriginal('))
