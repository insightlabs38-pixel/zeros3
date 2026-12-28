import pathlib,hashlib
p=pathlib.Path(__file__).parent;base=pathlib.Path('/workspace/scratch/59970b1bf780/zs-2527-src/zeros3.go');s=base.read_text()
assert hashlib.sha256(base.read_bytes()).hexdigest()=='9279d8ac80986e230bdd9cd6b05fe268fcee5f62a9318abeff4c0dbc8a7b539a'
a='''if m > 0 && m != c.M {
		for k > 0 && c.tolerates(protGeom{k: k, m: m}) == 0 {
			k--
		}
	}'''
b='''if m > 0 && m != c.M && k > 0 {
  // A balanced native placement can keep at most m columns in any one
  // group exactly when the total fits the sum of each group's capped room.
  // The greedy least-loaded eligible group fills that room before using
  // any group above m. This is the same maximum safe k as the search.
  groups:=map[string]int{}
  for _,d:=range c.Domains {groups[d.group()]++}
  room:=0
  for _,n:=range groups {room+=min(n,m)}
  k=min(k,max(0,room-m))
 }'''
assert s.count(a)==1;s=s.replace(a,b)
(p/'candidate.go.part').write_text(s)
