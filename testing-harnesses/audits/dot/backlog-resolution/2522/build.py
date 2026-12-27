import pathlib,hashlib
p=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-base235/zeros3.go');s=base.read_text()
assert hashlib.sha256(base.read_bytes()).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b,1)
rep('// geomFor is the shape of a new set for a pack of size bytes with n.m parity columns:', '''// classDataLimit bounds a class by actual declared group placement. The base
// configuration still promises its maximum k (validate checks it unchanged).
// A class with different positive parity can use fewer, longer data columns
// rather than reject every shape because the maximum k would be unsafe.
func (c *protectConfig) classDataLimit(m int) int {
 k:=min(c.K,len(c.Domains)-m)
 if m>0 && m!=c.M {
  for k>0 && c.tolerates(protGeom{k:k,m:m})==0 {k--}
 }
 return k
}

// geomFor is the shape of a new set for a pack of size bytes with n.m parity columns:''')
rep('limit = min(limit, len(c.Domains)-n.m)\n\t}', 'limit = c.classDataLimit(n.m)\n\t}')
rep('case !c.local() && cl.M > 0 && c.tolerates(protGeom{k: min(c.K, len(c.Domains)-cl.M), m: cl.M}) == 0:\n\t\t\treturn fmt.Errorf("protect: %s: the loss of one declared group would take more than %d columns of a set", cl.Root, cl.M)', '''case !c.local() && cl.M>0 && c.classDataLimit(cl.M)<1:
 return fmt.Errorf("protect: %s: no geometry can survive the loss of one declared group with %d parity columns",cl.Root,cl.M)''')
rep('g := protGeom{k: min(cfg.K, len(cfg.Domains)-n.m), m: n.m}\n\treturn fmt.Sprintf("the loss of its pack files and of any %d of the %d domains (%d declared groups)", n.m, len(cfg.Domains), cfg.tolerates(g))', '''g := protGeom{k:cfg.classDataLimit(n.m),m:n.m}
 return fmt.Sprintf("the loss of its pack files and of any %d of the %d domains (%d declared groups)",n.m,len(cfg.Domains),cfg.tolerates(g))''')
(p/'candidate.go.part').write_text(s)
