"""Seventh experiment: append the common offline roots directly from the same lease."""
from pathlib import Path
import difflib,sys

p=Path(sys.argv[1]); base=p.read_text()
i=base.index('\tvar curObjs []namespaceObject\n',base.index('func (s *Store) reachabilityScanOpts('))
j=base.index('\tvar uploads []*multipartUpload\n',i)
old=base[i:j]
candidate='''	covered := false
	if o.mark == nil && obs == nil {
		steps, covered, err = s.reachCurrentSteps()
		if err != nil {
			return reachabilityResult{}, err
		}
	}
	if !covered {
'''+''.join('\t'+line if line.strip() else line for line in old.splitlines(keepends=True))+'''	}
'''
new=base[:i]+candidate+base[j:]
anchor='// chunkFailure is one referenced digest'
assert new.count(anchor)==1
new=new.replace(anchor,'''// reachCurrentSteps flattens the common offline view directly. Bucket counts
// are capacity hints sampled under the same lock as the lease, never proof of
// membership. Large views use the existing staged path.
func (s *Store) reachCurrentSteps() ([]reachStep, bool, error) {
	const maxHint = 262144
	s.mu.Lock()
	n := 0
	for _, b := range s.buckets {
		if b.count > maxHint-n {
			s.mu.Unlock()
			return nil, false, nil
		}
		n += max(b.count, 0)
	}
	v, release, err := s.nsObjectView("")
	s.mu.Unlock()
	if err != nil {
		return nil, true, err
	}
	defer release()
	out := make([]reachStep, 0, n)
	for v.next() {
		e, err := v.value()
		if err != nil {
			return nil, true, s.nsFailed(err)
		}
		bucket, key, _ := strings.Cut(string(v.key), "\\x00")
		out = append(out, reachStep{kind: stepManifest, scope: scopeCurrent, bucket: bucket, key: key, uuid: e.manifestUUID, sha: e.manifestSHA256, size: e.size})
	}
	return out, true, s.nsFailed(v.err)
}

'''+anchor)
out=Path(sys.argv[2])
out.parent.mkdir(exist_ok=True,parents=True)
out.write_text(''.join(difflib.unified_diff(base.splitlines(keepends=True),new.splitlines(keepends=True),'a/zeros3.go','b/zeros3.go')))
