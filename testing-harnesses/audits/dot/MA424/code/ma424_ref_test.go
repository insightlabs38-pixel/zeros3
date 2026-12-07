package main

func (c *winCache) ma424Old(k winKey) bool {
	sh := c.shard(k)
	sh.mu.Lock()
	defer sh.mu.Unlock()
	if _, ok := sh.ents[k]; ok {
		return true
	}
	if _, ok := sh.flights[k]; ok {
		return true
	}
	if _, ok := sh.ghost[k]; ok {
		return true
	}
	if len(sh.ghostQ) >= winGhost {
		delete(sh.ghost, sh.ghostQ[0])
		sh.ghostQ = sh.ghostQ[1:]
	}
	sh.ghost[k] = struct{}{}
	sh.ghostQ = append(sh.ghostQ, k)
	c.st.bypass.Add(1)
	return false
}
