from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def replace(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
replace("type Store struct {\n","type Store struct {\n\tremoteLease *remoteRootLease\n")
replace("\ts, err := openStoreLocked(root, ownSegments, useCheckpoint, locatorCache, locatorTags, research.locatorOrdinals)\n",
'''	lease := takeRemoteRootLease(root)
	s, err := openStoreLocked(root, ownSegments, useCheckpoint, locatorCache, locatorTags, research.locatorOrdinals)
''')
a=s.index("	lease := takeRemoteRootLease(root)")
b=s.index("	if activateJournal",a)
x=s[a:b]
anchor='''		return nil, err
	}
	if ownSegments {'''
assert x.count(anchor)==1
s=s[:a]+x.replace(anchor,'''		lease.release()
		return nil, err
	}
	s.remoteLease = lease
	if ownSegments {''')+s[b:]
replace('''	defer closeRemoteStore(s.root) // the page cache and client live with the open store
''','''	if s.remoteLease != nil {
		defer s.remoteLease.release()
	} else {
		defer closeRemoteStore(s.root)
	}
''')
replace("var remoteStores sync.Map // filepath.Clean(store root) -> *remoteStore",
'''var remoteStores sync.Map // filepath.Clean(store root) -> *remoteStore

// A remote client is shared by local Store handles for the same root.
// Retiring a nonfinal handle cannot cancel another handle's reads.
// A new handle for this root waits out the last drain; different roots
// do not share that wait. Explicit administrative config rotation still
// uses closeRemoteStore independently.
type remoteRootLease struct {
	root string
	once sync.Once
}

type remoteRootUse struct {
	open int
	draining chan struct{}
}

var remoteRootUses = struct {
	sync.Mutex
	roots map[string]*remoteRootUse
}{roots: make(map[string]*remoteRootUse)}

func takeRemoteRootLease(root string) *remoteRootLease {
	root = filepath.Clean(root)
	for {
		remoteRootUses.Lock()
		u := remoteRootUses.roots[root]
		if u == nil {
			u = &remoteRootUse{}
			remoteRootUses.roots[root] = u
		}
		if done := u.draining; done != nil {
			remoteRootUses.Unlock()
			<-done
			continue
		}
		u.open++
		remoteRootUses.Unlock()
		return &remoteRootLease{root: root}
	}
}

func (l *remoteRootLease) release() {
	l.once.Do(func() {
		remoteRootUses.Lock()
		u := remoteRootUses.roots[l.root]
		u.open--
		if u.open != 0 {
			remoteRootUses.Unlock()
			return
		}
		u.draining = make(chan struct{})
		remoteRootUses.Unlock()
		defer func() {
			remoteRootUses.Lock()
			delete(remoteRootUses.roots, l.root)
			close(u.draining)
			remoteRootUses.Unlock()
		}()
		closeRemoteStore(l.root)
	})
}
''')
Path(sys.argv[2]).write_text(s)
