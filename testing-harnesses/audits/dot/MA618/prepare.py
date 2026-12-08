import hashlib,pathlib,sys
data=pathlib.Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(data).hexdigest()=='028c0dd632c51553318d96ba48f983597ebf06c459f79b83bde294bbe7c01771'
s=data.decode()
def ch(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
ch('''func (s *Store) tierPlacementScan616(tg *tierTargets, rs tierResolver) (reachabilityResult, error) {
	res, err := s.reachabilityScanOpts(reachOpts{raw616: tg.observer616(rs)})
	if err != nil {
		return res, err
	}
	res.materializeChunkMaps()
	return res, nil
}''','''func (s *Store) tierPlacementScan616(tg *tierTargets, rs tierResolver) (reachabilityResult, error) {
	return s.tierPlacementScan618(tg, rs, true)
}

func (s *Store) tierPlacementScan618(tg *tierTargets, rs tierResolver, materialize bool) (reachabilityResult, error) {
	res, err := s.reachabilityScanOpts(reachOpts{raw616: tg.observer616(rs)})
	if err == nil && materialize {
		res.materializeChunkMaps()
	}
	return res, err
}''')
a=s.index('func (s *Store) summarizeTargets')
helper="""// scanLooseLive618 keeps exactly the same lowercase digest names that a
// materialized ReferencedChunks map would contain, without constructing it.
func (s *Store) scanLooseLive618(refs *digestTable) (map[[32]byte]int64, error) {
	out := map[[32]byte]int64{}
	err := filepath.WalkDir(filepath.Join(s.root, "chunks"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		if d.IsDir() {
			return nil
		}
		sum, ok := hexDigest(d.Name())
		if !ok || !refs.has(sum) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out[sum] = info.Size()
		return nil
	})
	return out, err
}

"""
s=s[:a]+helper+s[a:]
a=s.index('func (s *Store) rebalance(rr reachabilityResult')
b=s.index('\nfunc ',a+5)
g=s[a:b]
old='''	loose, err := s.scanLooseLive(rr.ReferencedChunks)
	if err != nil {'''
new='''	var loose map[[32]byte]int64
	var err error
	if !opt.Apply && rr.ReferencedChunks == nil && rr.tbl != nil && tg.raw616 != nil {
		loose, err = s.scanLooseLive618(rr.tbl)
	} else {
		// Apply retains the old report/retirement representation even
		// if called with an already scanned binary result.
		if opt.Apply && rr.ReferencedChunks == nil && rr.tbl != nil && tg.raw616 != nil {
			rr.materializeChunkMaps()
		}
		loose, err = s.scanLooseLive(rr.ReferencedChunks)
	}
	if err != nil {'''
assert g.count(old)==1;g=g.replace(old,new);s=s[:a]+g+s[b:]
ch('rr, err := s.tierPlacementScan616(tg, pol.resolver())','rr, err := s.tierPlacementScan618(tg, pol.resolver(), opt.Apply)')
pathlib.Path(sys.argv[2]).write_text(s)
