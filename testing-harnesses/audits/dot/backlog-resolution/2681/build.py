from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
needle='''		var key [32]byte
		listed := false
		di := slices.IndexFunc(es, func(e packEntry) bool { return e.codec == packCodecNativeDict })'''
replacement='''		// Ordinary native packs store one context and its recovery copy. A
		// combined pack with additional context records must not assign all
		// native payloads to the first dictionary. Raw payloads carry no
		// context identity and use the ordinary fallback in such a pack.
		dictN := 0
		for _, e := range es {
			if e.codec == packCodecNativeDict {
				dictN++
			}
		}
		if dictN > 2 {
			if open() {
				cc.listNativeContexts(f, es, live, dest)
			}
			continue
		}
		var key [32]byte
		listed := false
		di := slices.IndexFunc(es, func(e packEntry) bool { return e.codec == packCodecNativeDict })'''
assert s.count(needle)==1
s=s.replace(needle,replacement)
where='// families splits g, in order, by the source dictionary of its records:'
helper='''// listNativeContexts classifies existing-format native records by the digest
// their payload actually cites. A header is only a nomination: load and
// liveCovered still verify the context and the live records, and transport
// verifies the encoded record or the staged pack's full decoded proof.
func (cc *coldCarry) listNativeContexts(f *os.File, es []packEntry, live *liveSet, dest func([32]byte) tier) {
	dicts := map[[32]byte]packEntry{}
	for _, e := range es {
		if e.codec == packCodecNativeDict {
			dicts[e.sha] = e
		}
	}
	for _, e := range es {
		if e.codec != packCodecNative || e.stored < packBlockHeader {
			continue
		}
		var h [packBlockHeader]byte
		if _, err := f.ReadAt(h[:], int64(e.off)); err != nil || h[1] != packCoderLZRC {
			continue
		}
		key := [32]byte(h[4:36])
		d, ok := dicts[key]
		if key != ([32]byte{}) && !ok {
			continue
		}
		r := coldCarryRec{f: f, e: e, dict: key}
		cc.srcLogical[key] += int64(e.logical)
		if !live.has(e.sha) {
			// Native dead records have an exact context. Raw records have
			// none; their ordinary fallback is not a context admission.
			// The full live-coverage check is required regardless.
			cc.dead[key] = append(cc.dead[key], r)
			continue
		}
		if dest != nil && dest(e.sha) != tierCold {
			continue
		}
		if _, dup := cc.recs[e.sha]; dup {
			continue
		}
		if _, ok := cc.dicts[key]; !ok {
			if key == ([32]byte{}) {
				cc.dicts[key] = &coldCarryDict{}
			} else {
				cc.dicts[key] = &coldCarryDict{f: f, e: d}
			}
		}
		cc.recs[e.sha] = r
		cc.liveLogical[key] += int64(e.logical)
	}
}

'''
assert s.count(where)==1;s=s.replace(where,helper+where);p.write_text(s)
