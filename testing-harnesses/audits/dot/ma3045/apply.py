#!/usr/bin/env python3
import sys
from pathlib import Path
src,patch,comparison=map(Path,sys.argv[1:])
s=src.read_text()
a=s.index('func TestDF92LooseInventoryConcurrentPublish(')
b=s.index('// Empty shard directories',a)
old=s[a:b]
r=old
def edit(x,y):
 global r
 assert r.count(x)==1,(r.count(x),x[:100])
 r=r.replace(x,y)
edit('''	var stop atomic.Bool
	var wg sync.WaitGroup
	for w := range 3 {''','''	var stop atomic.Bool
	var wg sync.WaitGroup
	stopAndWait := func() {
		stop.Store(true)
		wg.Wait()
	}
	defer stopAndWait()
	ready := make(chan bool, 3)
	for w := range 3 {''')
edit('''		go func() {
			defer wg.Done()
			for i := 0; !stop.Load(); i++ {''','''		go func() {
			defer wg.Done()
			announced := false
			defer func() {
				if !announced {
					ready <- false
				}
			}()
			for i := 0; !stop.Load(); i++ {''')
edit('''					if _, err := s.casWrite(b4Body(w*100000+i+50000, 700)); err != nil {
						t.Error(err)
						return
					}
				}
			}
		}()
	}
	deleted := 0''','''					if _, err := s.casWrite(b4Body(w*100000+i+50000, 700)); err != nil {
						t.Error(err)
						return
					}
					if !announced {
						announced = true
						ready <- true
					}
				}
			}
		}()
	}
	// The scheduled-pass reclaim assertion needs real reclaimable input.
	// Guarantee that each writer has published an orphan; keep all writers
	// running while the passes below compare their candidates to the walk.
	for range 3 {
		if !<-ready {
			t.Fatal("writer did not publish its first loose orphan")
		}
	}
	deleted := 0''')
edit('''	stop.Store(true)
	wg.Wait()
	for _, p := range passes()''','''	stopAndWait()
	for _, p := range passes()''')
patch.write_text(s[:a]+r+s[b:])
comparison.write_text(s[:b]+r.replace('TestDF92LooseInventoryConcurrentPublish','TestMA3045Fixed',1)+s[b:])
