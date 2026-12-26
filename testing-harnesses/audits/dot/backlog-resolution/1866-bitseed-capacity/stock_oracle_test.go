package main

func stockGF2IndexSource1866(base []byte, cfg gf2MatchConfig) gf2Index {
	slots := len(base) * cfg.alignments / cfg.stride
	index := make(gf2Index, slots)
	gf2IndexSourceRange(index, base, 0, len(base), cfg)
	return index
}
