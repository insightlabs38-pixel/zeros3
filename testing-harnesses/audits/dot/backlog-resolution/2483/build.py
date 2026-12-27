from pathlib import Path
import subprocess,sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a[:120]
 s=s.replace(a,b,1)
one('func (c *protectConfig) classOf(root string) (protClass, bool) {',Path(__file__).with_name('implementation.go.part').read_text()+'\nfunc (c *protectConfig) classOf(root string) (protClass, bool) {')
a=s.index('func protClassRoot(');b=s.index('\n}\n',a)+2;f=s[a:b]
f=f.replace('case "volume", "tree":','case "volume", "tree", "snapshot":',1)
q='\t}\n\treturn fmt.Errorf("protect: a class names a root as bucket:NAME, volume:ID or tree:ID, not %q", root)'
assert f.count(q)==1;f=f.replace(q,'''    case "prefix":
        bucket,prefix,ok:=strings.Cut(id,"/")
        if ok && prefix!="" && len(prefix)<=maxPolicyPrefixBytes && !strings.ContainsRune(prefix,0) && utf8.ValidString(prefix) && protClassRoot("bucket:"+bucket)==nil{return nil}
    }
    return fmt.Errorf("protect: a class names bucket:NAME, volume:ID, tree:ID, snapshot:ID or prefix:BUCKET/PREFIX, not %q",root)''')
s=s[:a]+f+s[b:]
a=s.index('func (s *Store) protClassify(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='u := &ownerMarks{inline:'
assert f.count(q)==1;f=f.replace(q,'u := &ownerMarks{extra:cfg.scopedClassOwners(),inline:',1)
q='\t\tfirst := true\n\t\tfor n := set;'
assert f.count(q)==1;f=f.replace(q,'\t\tfirst := true\n        ordinaryOwners:=0\n\t\tfor n := set;',1)
q='\t\t\to := u.sets.nodes[n].owner'
assert f.count(q)==1;f=f.replace(q,q+'\n            if !protScopedClass(u.owners[o]){ordinaryOwners++}',1)
q='x.need, x.many = x.need.join(needOf[o]), true'
assert f.count(q)==1;f=f.replace(q,'x.need = x.need.join(needOf[o])',1)
q='\t\treturn x\n\t}\n\tst := s.packSnap()'
assert f.count(q)==1;f=f.replace(q,'\t\tx.many=ordinaryOwners>1\n'+q,1)
s=s[:a]+f+s[b:]
one('class: the root, as bucket:NAME, volume:ID or tree:ID; -m gives its parity columns','class: bucket:NAME, volume:ID, tree:ID, snapshot:ID or prefix:BUCKET/PREFIX; -m gives parity columns')
one('type ownerMarks struct {\n\tname   func(UsageRoot) string','type ownerMarks struct {\n\textra func(UsageRoot) []string // optional overlapping protection scopes, alongside ordinary ownership\n\tname   func(UsageRoot) string')
a=s.index('func (u *ownerMarks) owner(');b=s.index('\n}\n',a)+2;f=s[a:b]
q='\to, ok := u.byName[name]'
assert f.count(q)==1
f=f.replace(q,'''\to:=u.namedOwner(name)
    if u.name==nil{u.byRoot[own]=o}
    return o
}
func (u *ownerMarks) namedOwner(name string) uint32 {
\to, ok := u.byName[name]''',1)
q='''\tif u.name == nil {
\t\tu.byRoot[own] = o
\t}
\treturn o
}'''
assert f.count(q)==1;f=f.replace(q,'''\treturn o
}

// rootSet preserves the ordinary root and adds each matching scope to the
// same immutable owner set. No change to ordinary usage accounting.
func (u *ownerMarks) rootSet(r UsageRoot,class uint8) uint32{
    set:=u.sets.push(0,u.owner(r),class)
    if u.extra!=nil{
        for _,name:=range u.extra(r){set=u.sets.push(set,u.namedOwner(name),class)}
    }
    return set
}''',1)
s=s[:a]+f+s[b:]
one('''\treturn func(c *snapCatalog) string {
\t\tif u.name == nil {''','''\treturn func(c *snapCatalog) string {
        if u.extra!=nil{return c.bucket+"\\x00"+c.id}
\t\tif u.name == nil {''')
for a,b in [('u.sets.push(0, u.owner(root), class)','u.rootSet(root,class)'),('u.sets.push(0, u.owner(UsageRoot{"snapshot", sn[0], sn[1], ""}), usageRetained)','u.rootSet(UsageRoot{"snapshot",sn[0],sn[1],""},usageRetained)'),('u.sets.push(0, u.owner(UsageRoot{"bucket", bucket, bucket, key}), usagePending)','u.rootSet(UsageRoot{"bucket",bucket,bucket,key},usagePending)'),('u.sets.push(0, u.owner(UsageRoot{"snapshot", r.snap.id, r.snap.bucket, r.snap.prefix}), usageRetained)','u.rootSet(UsageRoot{"snapshot",r.snap.id,r.snap.bucket,r.snap.prefix},usageRetained)')]:one(a,b)
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
