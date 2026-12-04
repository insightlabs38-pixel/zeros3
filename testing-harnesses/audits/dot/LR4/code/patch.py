from pathlib import Path
p=Path("zeros3.go");s=p.read_text()
a=s.index("type packFDCache struct")
z=s.index("// packRunReader reads",a)
part=s[a:z]
part=part.replace('closed bool\n\topens', 'closed bool\n\tprobePolicy uint8 // 0 stock LRU, 1 SIEVE, 2 FIFO; audit only\n\thand *packFD\n\topens')
part=part.replace('dead       bool // out of the cache: the last reader closes it','dead       bool // out of the cache: the last reader closes it\n\tvisited bool')
part=part.replace('c.m, c.max = map[string]*packFD{}, packFDLimit()', '''c.m, c.max = map[string]*packFD{}, packFDLimit()
		// Restricted to isolated research builds. A zero value still runs LRU.
		if c.probePolicy == 0 {
			switch os.Getenv("ZEROS3_LR4_FD_POLICY") {
			case "sieve": c.probePolicy = 1
			case "fifo": c.probePolicy = 2
			}
		}''')
part=part.replace('// get returns an open descriptor', '''func (c *packFDCache) touch(d *packFD) {
	switch c.probePolicy {
	case 1: d.visited = true
	case 2: // FIFO has no hit-side history
	default:
		c.unlink(d)
		c.front(d)
	}
}

// sieveEvictLocked preserves existing pinning: a referenced descriptor is
// kept even if this temporarily prevents reaching the configured cap.
func (c *packFDCache) sieveEvictLocked() bool {
	for i := 0; i < 2*len(c.m); i++ {
		if c.hand == nil || c.hand == &c.lru {
			c.hand = c.lru.prev
		}
		d := c.hand
		c.hand = d.prev
		if d.refs > 0 {
			continue
		}
		if d.visited {
			d.visited = false
			continue
		}
		c.dropLocked(d)
		return true
	}
	return false
}

// get returns an open descriptor''')
part=part.replace('d.refs++\n\t\tc.unlink(d)\n\t\tc.front(d)', 'd.refs++\n\t\tc.touch(d)')
part=part.replace('o.refs++\n\t\tc.unlink(o)\n\t\tc.front(o)', 'o.refs++\n\t\tc.touch(o)')
part=part.replace('''	c.front(d)
	for e := c.lru.prev;''','''	c.front(d)
	if c.probePolicy == 1 {
		for len(c.m) > c.max && c.sieveEvictLocked() {}
		return d, nil
	}
	for e := c.lru.prev;''')
part=part.replace('''func (c *packFDCache) dropLocked(d *packFD) {
	delete''','''func (c *packFDCache) dropLocked(d *packFD) {
	if c.hand == d {
		c.hand = d.prev
	}
	delete''')
if 'c.touch(d)' not in part or 'c.touch(o)' not in part or 'probePolicy uint8' not in part:
    raise SystemExit('bad patch target')
p.write_text(s[:a]+part+s[z:])
