from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func planBundleChunks(');b=s.index('\n}\n',a)+3
v=s[a:b]; key='\tslices.SortFunc(descs, func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) })'
assert v.count(key)==1
src='''// sortBundleInventory selects the stock sorter for small, already mostly
// ordered or prefix-skewed inputs. Both paths sort the exact full digest.
func sortBundleInventory(ds []bundleChunkDesc) {
	cmpDigest := func(a, b bundleChunkDesc) int { return bytes.Compare(a.sha[:], b.sha[:]) }
	if len(ds) >= 1024 {
		first := ds[0]
		prev := first
		var descents, same int
		for i := 1; i <= 32; i++ {
			cur := ds[(len(ds)-1)*i/32]
			if first.sha[0] == cur.sha[0] {
				same++
			}
			if cmpDigest(prev, cur) > 0 {
				descents++
			}
			prev = cur
		}
		if descents >= 4 && same < 28 && sortBundlePrefix(ds, cmpDigest) {
			return
		}
	}
	slices.SortFunc(ds, cmpDigest)
}

func sortBundlePrefix(ds []bundleChunkDesc, cmpDigest func(bundleChunkDesc, bundleChunkDesc) int) bool {
	var end, next [256]int
	for _, d := range ds {
		end[d.sha[0]]++
	}
	var n int
	for i, count := range end {
		if count > len(ds)*3/4 {
			return false
		}
		next[i], n = n, n+count
		end[i] = n
	}
	start := 0
	for k, stop := range end {
		for i := next[k]; i < stop; {
			dest := ds[i].sha[0]
			if int(dest) == k {
				i++
				next[k] = i
				continue
			}
			to := next[dest]
			ds[to], ds[i] = ds[i], ds[to]
			next[dest]++
		}
		slices.SortFunc(ds[start:stop], cmpDigest)
		start = stop
	}
	return true
}

'''
lead=s.rindex('// planBundleChunks sorts',0,a)
s=s[:lead]+src+s[lead:a]+v.replace(key,'\tsortBundleInventory(descs)')+s[b:]
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport("bytes";"slices")\n'+v.replace('func planBundleChunks(','func ma2706OldPlan('))
