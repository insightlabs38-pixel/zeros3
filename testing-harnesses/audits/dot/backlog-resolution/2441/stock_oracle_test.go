package main

func (p *RecoveryPlan) stockRecoveryDomains2441(domains []string) error {
	pl, set, err := protRestorePlaces(domains, "")
	if err != nil {
		return err
	}
	defer pl.close()
	mp, err := protMetaPlaces(pl, false)
	if err != nil {
		return err
	}
	gens, err := scanProtGens(mp)
	if err != nil {
		return err
	}
	g := gens.newest
	if g == nil {
		return recErr("the domains hold no intact metadata generation of set %s", set)
	}
	src := RecoverySource{Kind: "domains", ID: set, Seq: g.JournalSeq, Created: g.Created, Roots: len(p.Roots),
		Settings: []string{"buckets", "versioning", "lifecycle", "owners", "tier_policy", "protection"}}
	if g.StoreID != p.Store {
		return recErr("the domains hold set %s of store %s, not of %s", set, g.StoreID, p.Store)
	}
	if p.JournalSeq > g.JournalSeq {
		src.Behind = p.JournalSeq - g.JournalSeq
	}
	p.Sources = append(p.Sources, src)
	name := "domains:" + set[:min(16, len(set))]
	for i := range p.Roots {
		// What the generation holds is the store as of its cut; a root it predates is not in it, and which roots those are is
		// known only once it is restored. A generation that is not behind holds them all.
		if src.Behind == 0 {
			p.Roots[i].Covered = append(p.Roots[i].Covered, name)
		}
	}
	return nil
}
