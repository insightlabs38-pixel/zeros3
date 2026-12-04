from pathlib import Path
src=Path('lr11_test.go').read_text()
f=src[src.index('func lr11Case('):src.index('func TestLR11Study(')]
f=f.replace('func lr11Case(', 'func lr11DiskCase(').replace('r := f.remote(mode, shaped)', '''r := f.remote(mode, shaped)
	r.disk = openRemoteDiskCache(t.TempDir(), 8<<20, &r.stats)
	r.noteObject(f.body.side)''')
f=f[:f.index('\tfmt.Printf("LR11,')]+r'''
	fmt.Printf("DISK,%d,%d,%d,%d,%d,%d,%d,%d,%d\n", rep, mode, n, snap.Gets, snap.GetBytes, snap.DiskHits, snap.DiskWrites, snap.DiskBytes, lr11P95(hotTimes))
}
func TestLR11Disk(t *testing.T) {
	old, adapt := remoteCacheBytes, remoteAdaptive
	remoteCacheBytes, remoteAdaptive = 1<<20, false
	defer func() { remoteCacheBytes, remoteAdaptive = old, adapt }()
	f := lr11Setup(t, "kube-1")
	trace := lr11Trace(f, "mixed")
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 4; j++ {
			lr11DiskCase(t, f, "mixed", trace, uint8((j+rep)%4), false, rep)
		}
	}
}
'''
Path('disk_test.go').write_text('package main\nimport("bytes";"fmt";"sync";"testing";"time")\n'+f)
