#!/usr/bin/env python3
from pathlib import Path
import sys
src,features=sys.argv[1:]
f=set(features.split(','))
assert f <= {'probe','noroot','hash','closure','ranges','gate','fifo','queue'}
s=Path(src).read_text()
def once(old,new):
 global s
 assert s.count(old)==1,(s.count(old),old)
 s=s.replace(old,new,1)
def inside(a,z,old,new):
 global s
 i=s.index(a);j=s.index(z,i+len(a)); p=s[i:j]
 assert p.count(old)==1,(p.count(old),old)
 s=s[:i]+p.replace(old,new,1)+s[j:]
if 'probe' in f:
 once('''	if ck := canonKind(ra, man.TotalLength); canon != nil && (ck == repKindZip || ck == repKindExe && canon.Exe) {
		kind, ok = ck, true
	}''','''	if canon != nil {
		if ck := canonKind(ra, man.TotalLength); ck == repKindZip || ck == repKindExe && canon.Exe {
			kind, ok = ck, true
		}
	}''')
if 'noroot' in f:
 once('''func (rc *repReachCtx) closureOf(uuid string, man manifestV1) *repClosure {
	if cl, ok := rc.byUUID[uuid]; ok {''','''func (rc *repReachCtx) closureOf(uuid string, man manifestV1) *repClosure {
	if !rc.s.rep.mayHaveRoots.Load() {
		return nil // never-used stores need neither a file lookup nor a miss memo
	}
	if cl, ok := rc.byUUID[uuid]; ok {''')
 once('''	defer func() { rc.byUUID[uuid] = cl }()
	if !rc.s.rep.mayHaveRoots.Load() {
		return nil
	}
	root, err := rc.s.loadRepRoot(uuid)''','''	defer func() { rc.byUUID[uuid] = cl }()
	root, err := rc.s.loadRepRoot(uuid)''')
 once('''func (s *Store) verifyRepresentationsDeep(rr reachabilityResult, res *VerifyResult) {
	uuids''','''func (s *Store) verifyRepresentationsDeep(rr reachabilityResult, res *VerifyResult) {
	if !s.rep.mayHaveRoots.Load() {
		return
	}
	uuids''')
if 'hash' in f:
 once('func (s *Store) repCloneRoot(srcUUID string, dst manifestV1) bool {','''// repMatchesHex retains the canonical lower-case string identity check.
func repMatchesHex(sum [32]byte, want string) bool {
	var canonical [64]byte
	hex.Encode(canonical[:], sum[:])
	return string(canonical[:]) == want
}

func (s *Store) repCloneRoot(srcUUID string, dst manifestV1) bool {''')
 inside('func (s *Store) repCloneRoot','// ---- reachability','hex.EncodeToString(r.ObjSHA[:]) != dst.ObjectSHA256','!repMatchesHex(r.ObjSHA, dst.ObjectSHA256)')
 inside('func (rc *repReachCtx) closureOf','func (s *Store) repClosureOf','hex.EncodeToString(root.ObjSHA[:]) != man.ObjectSHA256','!repMatchesHex(root.ObjSHA, man.ObjectSHA256)')
 inside('func (s *Store) repOpenReader','// repOpenRootReader','hex.EncodeToString(root.ObjSHA[:]) != man.ObjectSHA256','!repMatchesHex(root.ObjSHA, man.ObjectSHA256)')
if 'closure' in f:
 once('chunks map[[32]byte]struct{} // physical chunks already counted','chunks map[string]struct{} // canonical digests emitted by repClosureFromSource')
 inside('func (s *Store) newRepReachCtx','func (rc *repReachCtx) count','chunks: map[[32]byte]struct{}{}','chunks: map[string]struct{}{}')
 inside('func (rc *repReachCtx) count','func (rc *repReachCtx) fault','make(map[[32]byte]struct{}, len(cl.chunks))','make(map[string]struct{}, len(cl.chunks))')
 once('''	for _, c := range cl.chunks {
		if sum, err := decodeHexSHA256(c.SHA256); err == nil {
			if _, dup := rc.chunks[sum]; !dup {
				rc.chunks[sum] = struct{}{}
				rc.res.RepChunkCount++
				rc.res.RepChunkBytes += c.Length
			}
		}
	}''','''	// Every entry is constructed from a verified-width digest using the same
	// canonical encoder; do not convert the same string back to binary.
	for _, c := range cl.chunks {
		if _, dup := rc.chunks[c.SHA256]; !dup {
			rc.chunks[c.SHA256] = struct{}{}
			rc.res.RepChunkCount++
			rc.res.RepChunkBytes += c.Length
		}
	}''')
if 'ranges' in f:
 inside('func concatLargeRange','// repOpenReader','''	buf := make([]byte, 64<<10)''','''	if hi <= lo {
		return nil
	}
	buf := make([]byte, min(64<<10, hi-lo))''')
 inside('func concatLargeRange','// repOpenReader','''		if _, err := w.Write(buf[:n]); err != nil {
			return err
		}''','''		if wrote, err := w.Write(buf[:n]); err != nil {
			return err
		} else if wrote != n {
			return io.ErrShortWrite
		}''')
if 'gate' in f:
 once('''	cond    *sync.Cond
	waiters int
}''','''	cond    *sync.Cond
	waiters int
	waiting atomic.Bool
}''')
 once('''	if g.n.Add(-1) == 0 {
		g.mu.Lock()
		if g.waiters > 0 {''','''	if g.n.Add(-1) == 0 && g.waiting.Load() {
		g.mu.Lock()
		if g.waiters > 0 {''')
 once('''	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cond == nil {
		g.cond = sync.NewCond(&g.mu)
	}''','''	g.mu.Lock()
	defer g.mu.Unlock()
	if g.n.Load() == 0 {
		return true
	}
	if ctx.Err() != nil || stop != nil && stop.Load() {
		return false
	}
	if g.cond == nil {
		g.cond = sync.NewCond(&g.mu)
	}''')
 once('''	g.waiters++
	defer func() { g.waiters-- }()''','''	g.waiters++
	g.waiting.Store(true)
	defer func() {
		g.waiters--
		if g.waiters == 0 {
			g.waiting.Store(false)
		}
	}()''')
if 'fifo' in f:
 once('''	doneOrd []string
	bytes''','''	doneOrd []string
	doneHead int
	bytes''')
 once('''		q.doneOrd = append(q.doneOrd, sha)
		if len(q.doneOrd) > repDeferDoneMax {
			delete(q.done, q.doneOrd[0])
			q.doneOrd = q.doneOrd[1:]
		}''','''		if len(q.doneOrd) < repDeferDoneMax {
			q.doneOrd = append(q.doneOrd, sha)
		} else {
			delete(q.done, q.doneOrd[q.doneHead])
			q.doneOrd[q.doneHead] = sha
			q.doneHead = (q.doneHead + 1) % repDeferDoneMax
		}''')
if 'queue' in f:
 once('''	more        []repWaiter // identical content requested while this job was queued or running
}

type repWaiter struct {
	man         manifestV1
	bucket, key string
}''','''	more        []repWaiter // identical content requested while this job was queued or running
	waiting     int         // also includes waiters handed to the worker during cloning
}

type repWaiter struct {
	uuid, bucket, key string
	size              int64
}''')
 inside('type repQueue struct','// RepDeferredStats','running int','running int\n\twaiting int // globally bounded independent of unique admitted jobs')
 once('''			q.abandoned.Add(1 + int64(len(j.more)))
			delete(q.byKey, j.sha)
		}
		q.pending, q.bytes = nil, 0''','''			q.abandoned.Add(1 + int64(len(j.more)))
			delete(q.byKey, j.sha)
			q.bytes -= j.size // leave in-flight jobs charged until their workers return
			q.waiting -= j.waiting
		}
		q.pending = nil''')
 once('''		j.more = append(j.more, repWaiter{man: man, bucket: bucket, key: key})
		q.coalesced.Add(1)''','''		if q.waiting >= q.maxJobs {
			q.dropped.Add(1)
			return // only optional shadow work is skipped; the PUT is already committed
		}
		j.more = append(j.more, repWaiter{uuid: man.ManifestUUID, bucket: bucket, key: key, size: man.TotalLength})
		j.waiting++
		q.waiting++
		q.coalesced.Add(1)''')
 once('''		q.mu.Lock()
		delete(q.byKey, j.sha)
		q.bytes -= j.size
		q.running--''','''		q.mu.Lock()
		if q.byKey[j.sha] == j {
			delete(q.byKey, j.sha)
		}
		q.abandoned.Add(int64(len(j.more)))
		q.waiting -= j.waiting
		q.bytes -= j.size
		q.running--''')
 once('''	waiters := j.more
	j.more = nil
	q.mu.Unlock()''','''	waiters := j.more
	j.more = nil
	// This job no longer accepts waiters. The completed root is already
	// remembered, so a later admission can independently clone it.
	if q.byKey[j.sha] == j {
		delete(q.byKey, j.sha)
	}
	q.mu.Unlock()''')
 once('''		if s.repManifestLive(w.bucket, w.key, w.man.ManifestUUID) && s.repCloneRoot(primary, w.man) {
			q.cloned.Add(1)
		}''','''		dst := manifestV1{ManifestUUID: w.uuid, ObjectSHA256: j.sha, TotalLength: w.size}
		if s.repManifestLive(w.bucket, w.key, w.uuid) && s.repCloneRoot(primary, dst) {
			q.cloned.Add(1)
		}''')
print(s,end='')
