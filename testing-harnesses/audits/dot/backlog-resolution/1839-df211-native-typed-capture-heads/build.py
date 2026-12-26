from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
def inc(a,b,n=1):
 global s
 assert s.count(a)==n,(a,s.count(a))
 s=s.replace(a,b)
inc('k == nil || out[m.ID] != nil || k == volumeKind','k == nil || out[rootTxnKey(k,m.ID)] != nil || k == volumeKind')
inc('out[m.ID] = r\n\t}\n\treturn out, nil\n}\n\n// volLogAfter','out[rootTxnKey(k,m.ID)] = r\n\t}\n\treturn out, nil\n}\n\n// volLogAfter')
inc('ms[i].Kind == "volume" && c.heads[ms[i].ID] == nil','ms[i].Kind == "volume" && c.heads[rootTxnKey(volumeKind,ms[i].ID)] == nil')
inc('for id, r := range heads {\n\t\t\t\tif err == nil && view {\n\t\t\t\t\tc.pins = append(c.pins, s.pinRoot(volKey(id, r.gen)))','for _, r := range heads {\n\t\t\t\tid:=r.id\n\t\t\t\tif err == nil && view {\n\t\t\t\t\tc.pins = append(c.pins, s.pinRoot(volKey(id, r.gen)))')
inc('c.heads[vol] = &bundleRoot{kind: volumeKind','c.heads[rootTxnKey(volumeKind,vol)] = &bundleRoot{kind: volumeKind',2)
inc('r := c.heads[m.ID]','r := c.heads[rootTxnKey(m.rootKind(),m.ID)]',3)
# ViewMember has no rootKind; recover the already typed live request.
inc('m := &rec.Members[at[i]]\n\t\tif m.Kind != "snapshot" {\n\t\t\tr := c.heads[rootTxnKey(m.rootKind(),m.ID)]','m := &rec.Members[at[i]]\n\t\tif m.Kind != "snapshot" {\n\t\t\tr := c.heads[rootTxnKey(live[i].rootKind(),m.ID)]')
inc('c.frozen[m.ID] != nil || c.taken[m.ID]','m.Kind=="volume"&&c.frozen[m.ID] != nil || m.Kind=="tree"&&c.taken[m.ID]')
Path(sys.argv[2]).write_text(s)
subprocess.run(['gofmt','-w',sys.argv[2]],check=True)
