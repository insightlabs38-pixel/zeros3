from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='return verifyPackFileSeed(path, accept, damaged, false)'
b='return verifyPackFileSeed(path, accept, damaged, 0)'
assert s.count(a)==1;s=s.replace(a,b)
for a,b in (
 (', seed bool) (packInfo, []packEntry, error) {', ', seedMinDiskBytes int64) (packInfo, []packEntry, error) {'),
 ('\tf.seed = seed\n','\tf.seedMinDiskBytes = seedMinDiskBytes\n'),
 ('\tseed      bool // windows offer their pages to the page cache (deep verify)','\tseedMinDiskBytes int64 // zero disables seeding; positive always seeds memory'),
 ('''	if f.seed {
		ctx = context.WithValue(ctx, remoteSeedKey{}, true)
	}''','''	if f.seedMinDiskBytes > 0 {
		ctx = context.WithValue(ctx, remoteSeedKey{}, f.seedMinDiskBytes)
	}'''),
 ('''				if err == nil && !cached && ctx.Value(remoteSeedKey{}) != nil {
					st.seed(b.side.Key, b.side.ObjectSize, b.side.Offset+at, seg[:k])''','''				if err == nil && !cached {
					if floor, ok := ctx.Value(remoteSeedKey{}).(int64); ok {
						st.seed(b.side.Key, b.side.ObjectSize, b.side.Offset+at, seg[:k], floor)
					}'''),
 ('off int64, data []byte) {\n\tif remoteCacheBytes <= 0','off int64, data []byte, minDiskBytes int64) {\n\tif remoteCacheBytes <= 0'),
):
 assert s.count(a)==1,a
 s=s.replace(a,b)
a=s.index('func (r *remoteStore) seed(')
b=s.index('// settle publishes',a)
x=s[a:b]
assert x.count('if name != "" {')==1
s=s[:a]+x.replace('if name != "" {','if name != "" && r.disk.limit >= minDiskBytes {')+s[b:]
a='''	errs := make([]error, len(packs))
	parallelFor(len(packs), min(maintWorkers(), 4), 1, func(k int) {
		_, _, errs[k] = verifyPackFileSeed(st.packs[packs[k]].path, nil, nil, true)'''
b='''	errs := make([]error, len(packs))
	var streamBytes int64
	for _, k := range packs {
		n := st.packs[k].size
		if n > 0 {
			streamBytes += min(n, math.MaxInt64-streamBytes)
		}
	}
	// When the full verified stream dwarfs the disk cache, seeding the
	// stream can churn most pages before the later whole-object pass.
	// The memory seed, independent pack proof, and all demand fills remain.
	minDiskBytes := max(int64(1), streamBytes/4)
	parallelFor(len(packs), min(maintWorkers(), 4), 1, func(k int) {
		_, _, errs[k] = verifyPackFileSeed(st.packs[packs[k]].path, nil, nil, minDiskBytes)'''
assert s.count(a)==1
Path(argv[2]).write_text(s.replace(a,b))
