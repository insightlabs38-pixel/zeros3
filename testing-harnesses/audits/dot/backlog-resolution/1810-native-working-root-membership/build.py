from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''	for _, r := range c.roots {
		if got := under(r.refs, nil); len(got) > 0 {
			if r.geo == snapGeo {
				r.key, _, _ = strings.Cut(r.key, "/")
			}
			found(r.kind(), r.key, got)
		}
	}
}'''
b='''	for _, r := range c.roots {
		if got := under(r.refs, nil); len(got) > 0 {
			if r.geo == snapGeo {
				r.key, _, _ = strings.Cut(r.key, "/")
			}
			found(r.kind(), r.key, got)
		}
	}
	// A writer's held raw blocks belong to the same captured uncommitted
	// root as its staged map. The caller deduplicates (root,digest) pairs.
	// These are physical working-root incidences, not committed versions.
	at:=0
	for _,sp:=range c.spans {
		var got []int32
		for _,ch:=range c.blocks[at:sp.end] {
			if i:=bin.find(ch.sum);i>=0 {got=append(got,int32(bin.lens[i]))}
		}
		at=sp.end
		if len(got)!=0 {
			slices.Sort(got)
			kind:="volume"; if sp.tree {kind="filetree"}
			found(kind,sp.id+"/uncommitted",slices.Compact(got))
		}
	}
}'''
assert s.count(a)==1
s=s.replace(a,b)
a='''// (current objects, retained historical versions, active multipart parts,
// durable snapshot entries and volume generations, named exactly as rootRef) that name'''
b='''// (current objects, retained historical versions, active multipart parts,
// durable snapshot entries, typed volume/tree generations and registered
// working roots, named exactly as rootRef) that name'''
assert s.count(a)==1
s=s.replace(a,b)
a="""// rootRef identifies one authoritative GC root -- exactly the same five
// categories computeReachability already enumerates (current objects,
// retained historical versions, active multipart uploads, durable
// snapshots, volume generations), named the same way checkRoot's own "subject" strings
// already are. M8G-C's entire store-wide sharing analysis is "does any
// *other* rootRef also reference this digest" -- there is no sixth root
// category anywhere else in the codebase this could miss."""
b="""// rootRef identifies a root in the sharing diagnostic: current objects,
// retained histories, multipart parts, durable snapshots and typed roots
// (committed volume/tree generations and registered working state).
// The analysis answers whether another named root references the digest,
// independent of the separate fail-closed reachability/verification checks."""
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
