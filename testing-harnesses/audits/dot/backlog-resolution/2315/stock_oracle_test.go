package main
import("bytes";"cmp";"fmt";"maps";"slices")
func (s *Store) stockAuthorityRevertAll2315() (AuthRevertReport, error) {
	var rep AuthRevertReport
	files, err := s.authFiles()
	if err != nil {
		return rep, err
	}
	depth := make(map[[32]byte]byte, len(files))
	for _, f := range files {
		r, err := s.authLoad(f)
		if err != nil {
			return rep, err
		}
		if r != nil {
			depth[f] = r.Depth
		}
	}
	rep.Records = len(depth)
	// No record may be retired unless every live manifest was enumerated and
	// materialized: the error of an incomplete walk returns before any retirement.
	err = s.eachLiveManifest(nil, func(lm liveMan) error {
		sha, err := decodeHexSHA256(lm.man.ObjectSHA256)
		if err != nil {
			return nil
		}
		if _, ok := depth[sha]; !ok {
			return nil
		}
		if err := s.materializeCDC(lm.man); err != nil {
			return fmt.Errorf("reverting %s/%s: %w", lm.bucket, lm.key, err)
		}
		for _, c := range lm.man.Chunks {
			sum, _ := decodeHexSHA256(c.SHA256)
			if n, err := s.casStat(sum); err != nil || n != c.Length {
				return fmt.Errorf("reverting %s/%s: chunk %x is not present after materialization", lm.bucket, lm.key, sum[:6])
			}
		}
		rep.Materialized++
		return nil
	})
	if err != nil {
		return rep, fmt.Errorf("authority revert: live manifests: %w", err)
	}
	fireTestHook(hookAuthRevertMaterial)
	order := slices.Collect(maps.Keys(depth))
	slices.SortFunc(order, func(a, b [32]byte) int { return cmp.Or(cmp.Compare(depth[b], depth[a]), bytes.Compare(a[:], b[:])) })
	for _, sha := range order {
		if err := s.authRetire(sha); err != nil {
			return rep, err
		}
		rep.Retired++
	}
	lowered, err := s.authLowerFloor()
	rep.LoweredTo = lowered
	return rep, err
}
