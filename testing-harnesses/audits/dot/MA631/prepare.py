from pathlib import Path
import sys,hashlib
p=Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(p).hexdigest()=='72ad4a76b95ae7e815bf71ca6b38a25654bf82ffce428a385dfdd9b8e6016e5d'
s=p.decode()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
edit('''	if !opt.Apply && rr.ReferencedChunks == nil && rr.tbl != nil && tg.raw616 != nil {
		loose, err = s.scanLooseLive618(rr.tbl)
	} else {
		// Apply retains the old report/retirement representation even
		// if called with an already scanned binary result.
		if opt.Apply && rr.ReferencedChunks == nil && rr.tbl != nil && tg.raw616 != nil {
			rr.materializeChunkMaps()
		}
		loose, err = s.scanLooseLive(rr.ReferencedChunks)
	}''','''	if rr.ReferencedChunks == nil && rr.tbl != nil && tg.raw616 != nil &&
		(!opt.Apply || rr.manTbl != nil && len(tg.want) == 0) {
		loose, err = s.scanLooseLive618(rr.tbl)
	} else {
		loose, err = s.scanLooseLive(rr.ReferencedChunks)
	}''')
edit('''	rr, err := s.tierPlacementScan618(tg, pol.resolver(), opt.Apply)
	if err != nil {
		return RebalanceResult{}, err
	}
	res, err := s.rebalance(rr, tg, opt)''','''	rr, err := s.tierPlacementScan618(tg, pol.resolver(), false)
	if err != nil {
		return RebalanceResult{}, err
	}
	// Healthy Apply needs only the scanner's binary membership and
	// manifest tags. Keep the old report backing for exceptional scans.
	if opt.Apply && (!rr.OK() || len(tg.want) != 0 || rr.manTbl == nil) {
		rr.materializeChunkMaps()
	}
	res, err := s.rebalance(rr, tg, opt)''')
# Keep the hand-built internal helper fallback as before.
edit('''	} else {
		loose, err = s.scanLooseLive(rr.ReferencedChunks)
	}
	if err != nil {
		return res, fmt.Errorf("tier rebalance: scanning chunks: %w", err)
	}''','''	} else {
		if opt.Apply && rr.ReferencedChunks == nil && rr.tbl != nil && tg.raw616 != nil {
			rr.materializeChunkMaps()
		}
		loose, err = s.scanLooseLive(rr.ReferencedChunks)
	}
	if err != nil {
		return res, fmt.Errorf("tier rebalance: scanning chunks: %w", err)
	}''')
Path(sys.argv[2]).write_text(s)
