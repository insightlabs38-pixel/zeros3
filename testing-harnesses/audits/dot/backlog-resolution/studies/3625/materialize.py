import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
a='''// loadSmall reads the segments, once per pass. A segment that fails its CRC is removed: its entries are misses.'''
b='''// rgPlanSmallRecords checks the complete framing before a segment can change
// the cache view. A damaged later segment must not partially replace older entries.
func rgPlanSmallRecords(b []byte) ([]byte, bool) {
	n := len(b) - 4
	if n < 4 || string(b[:4]) != rgPlanSmallMagic || crc32.Checksum(b[:n], castagnoliTable) != binary.LittleEndian.Uint32(b[n:]) {
		return nil, false
	}
	body := b[4:n]
	for r := body; len(r) != 0; {
		if len(r) < 37 {
			return nil, false
		}
		n := binary.LittleEndian.Uint32(r[33:37])
		r = r[37:]
		if n == rgPlanGone {
			continue
		}
		if uint64(n) > uint64(len(r)) {
			return nil, false
		}
		r = r[n:]
	}
	return body, true
}

// loadSmall reads the segments, once per pass. A segment with damaged framing or CRC
// is removed without updating the previously loaded view.'''
assert s.count(a)==1
s2=s.replace(a,b)
a='''		n := len(b) - 4
		ok := n >= 4 && string(b[:4]) == rgPlanSmallMagic && crc32.Checksum(b[:n], castagnoliTable) == binary.LittleEndian.Uint32(b[n:])
		for r := b[min(4, len(b)):max(n, min(4, len(b)))]; ok && len(r) > 0; {
			if len(r) < 37 {
				ok = false
				break
			}
			name, n := rgPlanName(r[0], [32]byte(r[1:33])), binary.LittleEndian.Uint32(r[33:37])
			if r = r[37:]; n == rgPlanGone {
				c.dropSmall(name)
				continue
			}
			if uint64(n) > uint64(len(r)) {
				ok = false
				break
			}
			c.setSmall(name, &rgSmallEnt{payload: r[:n:n]})
			r = r[n:]
		}
		if !ok {
			c.st.Corrupt++
			os.Remove(p)
			continue
		}'''
b='''		r, ok := rgPlanSmallRecords(b)
		if !ok {
			c.st.Corrupt++
			os.Remove(p)
			continue
		}
		for len(r) > 0 {
			name, n := rgPlanName(r[0], [32]byte(r[1:33])), binary.LittleEndian.Uint32(r[33:37])
			r = r[37:]
			if n == rgPlanGone {
				c.dropSmall(name)
				continue
			}
			c.setSmall(name, &rgSmallEnt{payload: r[:n:n]})
			r = r[n:]
		}'''
assert s2.count(a)==1
s2=s2.replace(a,b)
# n local is no longer used below; segment bytes uses len(b), not n.
pathlib.Path('studies/3625/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),'a/zeros3.go','b/zeros3.go')))
