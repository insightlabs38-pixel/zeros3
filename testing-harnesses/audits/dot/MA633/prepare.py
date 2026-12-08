from pathlib import Path
import sys,hashlib
r=Path(sys.argv[1]).read_bytes()
assert hashlib.sha256(r).hexdigest()=='72ad4a76b95ae7e815bf71ca6b38a25654bf82ffce428a385dfdd9b8e6016e5d'
s=r.decode()
a='''	rr, err := s.tierPlacementScan618(tg, pol.resolver(), opt.Apply)
	if err != nil {
		return RebalanceResult{}, err
	}
	res, err := s.rebalance(rr, tg, opt)'''
b='''	rr, err := s.tierPlacementScan618(tg, pol.resolver(), false)
	if err != nil {
		return RebalanceResult{}, err
	}
	if opt.Apply {
		if rr.OK() && rr.tbl != nil && len(rr.invalidChunks) == 0 && len(tg.want) == 0 {
			// Retain exact name lookup for the loose walker. The raw
			// report reads authoritative lengths directly from the table.
			rr.ReferencedChunks = make(map[string]bool, rr.tbl.len())
			var name [64]byte
			for i := range rr.tbl.keys {
				hex.Encode(name[:], rr.tbl.keys[i][:])
				rr.ReferencedChunks[string(name[:])] = true
			}
			rr.ValidChunks = rr.ReferencedChunks
		} else {
			rr.materializeChunkMaps()
		}
	}
	res, err := s.rebalance(rr, tg, opt)'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
