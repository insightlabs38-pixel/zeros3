package main

import "fmt"

func (s *Store) stockAuthAvailable2311(man manifestV1) (handled bool, err error) {
	if !s.authMay() {
		return false, nil
	}
	sha, derr := decodeHexSHA256(man.ObjectSHA256)
	if derr != nil {
		return false, nil
	}
	if r, lerr := s.authLoad(sha); lerr != nil || r == nil {
		return false, nil
	}
	var res reachabilityResult
	a := s.newAuthReachCtx(&res)
	var chunks []chunkRef
	rec, lerr := s.authLoad(sha)
	if lerr != nil {
		return true, lerr
	}
	if rec.Size != man.TotalLength {
		return true, errAuthMismatch
	}
	if _, merr := a.mark(sha, func(c []chunkRef) { chunks = append(chunks, c...) }, map[[32]byte]bool{}, 1); merr != nil {
		return true, merr
	}
	for _, c := range chunks {
		sum, _ := decodeHexSHA256(c.SHA256)
		if n, serr := s.casStat(sum); serr != nil || n != c.Length {
			return true, fmt.Errorf("component %s unavailable", c.SHA256[:12])
		}
	}
	return true, nil
}
