from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
replace('func scanSegmentFile(path string) (segScan, error) {','''func scanSegmentFile(path string) (segScan, error) {
	return scanSegmentFileVisiting(path, nil)
}

// The visitor sees records after record validation, before final prefix selection.
// It must not keep any part of the borrowed scratch buffer.
func scanSegmentFileVisiting(path string, visit func(packEntry, []byte)) (segScan, error) {''')
a=s.index('func scanSegmentFileVisiting(');b=s.index('// recoverSegments runs at open',a)
part=s[a:b]
o='''		e.off = uint64(sc.valid) + uint64(rh)
'''
assert part.count(o)==1
s=s[:a]+part.replace(o,o+'''		if visit != nil {
			visit(e, buf[lo+int(rh):lo+int(rh)+int(e.stored)])
		}
''')+s[b:]
replace('func (c *segScanMemo) get(path string, exact bool) (segScan, error) {','''func (c *segScanMemo) get(path string, exact bool) (segScan, error) {
	return c.getVisiting(path, exact, nil, nil)
}

func (c *segScanMemo) getVisiting(path string, exact bool, visit func(packEntry, []byte), scanned *bool) (segScan, error) {''')
a=s.index('func (c *segScanMemo) getVisiting');b=s.index('// drop forgets',a)
part=s[a:b]
assert part.count('sc, err := scanSegmentFile(path)')==1
s=s[:a]+part.replace('sc, err := scanSegmentFile(path)','''if scanned != nil {
		*scanned = true
	}
	sc, err := scanSegmentFileVisiting(path, visit)''')+s[b:]
replace('func txnUnitsOf(root string, format storeFormat, live bool, memo *segScanMemo) ([]txnUnit, error) {','''var ma1659Trial bool

// collectOwnedTxnUnits only fuses payload reads under the exclusive open.
// Leave a cache-hit scan, or a live shared open, on the existing read path.
func collectOwnedTxnUnits(memo *segScanMemo, path string, key []byte, tag [16]byte) ([]txnUnit, error) {
	type candidate struct {
		u txnUnit
		segmentOff uint64
	}
	var candidates []candidate
	var verifier hash.Hash
	var scanned bool
	sc, err := memo.getVisiting(path, true, func(e packEntry, data []byte) {
		if len(data) < txnFixedBytes || string(data[:4]) != txnMagic {
			return
		}
		if verifier == nil {
			verifier = hmac.New(sha256.New, key)
		}
		u, ok := decodeTxnUnitMAC(key, tag, data, verifier)
		if !ok {
			return
		}
		copyBytes := make([]byte, len(u.tail)+len(u.frames))
		copy(copyBytes, u.tail)
		copy(copyBytes[len(u.tail):], u.frames)
		n := len(u.tail)
		u.tail, u.frames = copyBytes[:n], copyBytes[n:]
		candidates = append(candidates, candidate{u,e.off})
	}, &scanned)
	if err != nil || sc.badHdr || sc.sealed {
		return nil, err
	}
	if !scanned {
		return readTxnUnits(path, sc.entries, key, tag)
	}
	n := 0
	for _, x := range candidates {
		if x.segmentOff >= uint64(sc.valid) {
			break
		}
		n++
	}
	if n == 0 {
		return nil,nil
	}
	units := make([]txnUnit,n)
	for i := range units {
		units[i] = candidates[i].u
	}
	return units,nil
}

func txnUnitsOf(root string, format storeFormat, live bool, memo *segScanMemo) ([]txnUnit, error) {''')
replace('''		sc, err := memo.scan(path)
		if err == nil && !sc.sealed && !sc.badHdr {''','''		if ma1659Trial && !live {
			us, err := collectOwnedTxnUnits(memo, path, key, tag)
			if err != nil {
				return nil, fmt.Errorf("txn units: reading %s: %w", de.Name(), err)
			}
			units = append(units, us...)
			continue
		}
		sc, err := memo.scan(path)
		if err == nil && !sc.sealed && !sc.badHdr {''')
p.write_text(s)
