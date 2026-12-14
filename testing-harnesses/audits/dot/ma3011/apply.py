from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def sub(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new,1)
sub("func deltaManifestDiff(target, base []bundleManifestRef)","func deltaManifestDiff(target, base []bundleManifestRef, keepShared bool)")
sub("\t\t} else {\n\t\t\tshared = append(shared, r)","\t\t} else if keepShared {\n\t\t\tshared = append(shared, r)")
sub("refs, _, err = deltaManifestDiff(tp.refs, bp.refs)","refs, _, err = deltaManifestDiff(tp.refs, bp.refs, !ma3011Omit.Load())")
sub("transferred, shared, err = deltaManifestDiff(refs, bp.refs)","transferred, shared, err = deltaManifestDiff(refs, bp.refs, true)")
sub("// ---- export -----------------------------------------------------------------\n\n// exportDelta", "var ma3011Omit atomic.Bool\n\n// ---- export -----------------------------------------------------------------\n\n// exportDelta")
Path(sys.argv[2]).write_text(s)
