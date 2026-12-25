package main

import "maps"

// manifestMap is a scan's live manifests: UUID and digest.
func (r reachabilityResult) manifestMap() map[string][32]byte { return maps.Collect(r.mans.all) }

// uuidMap is the graph's count of roots for each manifest UUID.
func (g *liveGraph) uuidMap() map[string]uint32 {
	m := map[string]uint32{}
	for id, n := range g.uuidCounts {
		if n < 0 || m[id] != 0 {
			panic("manifest UUID count")
		}
		m[id] = uint32(n)
	}
	return m
}
