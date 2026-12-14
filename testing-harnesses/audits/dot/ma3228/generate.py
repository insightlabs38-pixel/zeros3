from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index("func (s *Store) authAvailable(")
hi=s.index("type authVLoc struct",lo)
tail=s[lo:hi]
old='''	var res reachabilityResult
	a := s.authReachContext(&res, false)
	var chunks []chunkRef'''
assert tail.count(old)==1
new='''	// The earlier read chooses authority versus CDC. This independent
	// read is the root the proof validates, even if its form changed.
	root, proofErr := s.authLoad(sha)
	if proofErr != nil {
		return true, proofErr
	}
	if root == nil {
		return true, fmt.Errorf("%w: %x", errAuthMissing, sha[:6])
	}
	if root.Size != man.TotalLength {
		return true, errAuthMismatch
	}
	if root.Form == authFormPin && root.Depth == 0 && len(root.Bases) == 0 && len(root.Pieces) <= 16 {
		for _, piece := range root.Pieces {
			if n, err := s.casStat(piece.SHA); err != nil || n != piece.Len {
				return true, fmt.Errorf("component %x unavailable", piece.SHA[:6])
			}
		}
		return true, nil
	}
	var res reachabilityResult
	a := s.authReachContext(&res, false)
	a.recs[sha] = root
	var chunks []chunkRef'''
b.write_text(s[:lo]+tail.replace(old,new)+s[hi:])
