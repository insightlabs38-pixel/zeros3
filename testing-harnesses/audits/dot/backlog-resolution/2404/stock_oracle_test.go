package main

import "path/filepath"

func (p *RecoveryPlan) stockRecoveryArchives2404(files []string) error {
	if len(files) == 0 {
		return nil
	}
	v, err := openBundles(files, false)
	if err != nil {
		return err
	}
	defer closeBundles(v)
	for _, a := range v.bundles.archives {
		st := a.stats()
		src := RecoverySource{Kind: "archive", ID: st.ID, File: filepath.Base(a.name), Bases: st.Bases, Roots: len(st.Roots)}
		src.Settings = recoveryArchiveSettings(st.Roots)
		for _, ar := range st.Roots {
			for i := range p.Roots {
				r := &p.Roots[i]
				if r.held(ar) {
					r.Covered = append(r.Covered, "archive:"+st.ID[:16])
				}
			}
		}
		p.Sources = append(p.Sources, src)
	}
	return nil
}
