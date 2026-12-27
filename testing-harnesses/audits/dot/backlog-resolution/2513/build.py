import pathlib,difflib
src=pathlib.Path('/tmp/zs-base235/zeros3.go').read_text();s=src
def replace(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a))
 s=s.replace(a,b,1)
replace('class: the root, as bucket:NAME, volume:ID or tree:ID; -m gives its parity columns','class: bucket:NAME, volume:ID, tree:ID or volume-range:ID:OFFSET:LENGTH; -m gives its parity columns')
replace('Root  string `json:"root"` // bucket:NAME, volume:ID or tree:ID','Root  string `json:"root"` // bucket:NAME, volume:ID, tree:ID or volume-range:ID:OFFSET:LENGTH')
replace('// protClassRoot checks a root\'s name as a class names it.', '''// A volume range is an additional promise about the intersecting committed bytes of every
// captured generation. It never lowers the ordinary volume or another owner's promise.
// All map structure of each intersecting generation is included conservatively.
type protVolumeRange struct {
 name, id string
 off, end int64
}
func parseProtVolumeRange(name string) (protVolumeRange, bool) {
 p := strings.Split(name, ":")
 if len(p)!=4 || p[0]!="volume-range" || !validSnapshotUUID(p[1]) {return protVolumeRange{},false}
 off,e:=strconv.ParseInt(p[2],10,64)
 n,f:=strconv.ParseInt(p[3],10,64)
 if e!=nil || f!=nil || off<0 || n<=0 || off>math.MaxInt64-n || strconv.FormatInt(off,10)!=p[2] || strconv.FormatInt(n,10)!=p[3] {return protVolumeRange{},false}
 return protVolumeRange{name,p[1],off,off+n},true
}

// protClassRoot checks a root's name as a class names it.''')
replace('case "volume", "tree":\n\t\tif validSnapshotUUID(id) {\n\t\t\treturn nil\n\t\t}\n\t}\n\treturn fmt.Errorf("protect: a class names a root as bucket:NAME, volume:ID or tree:ID, not %q", root)', '''case "volume", "tree":
  if validSnapshotUUID(id) {return nil}
 case "volume-range":
  if _,ok:=parseProtVolumeRange(root);ok{return nil}
 }
 return fmt.Errorf("protect: a class names a root as bucket:NAME, volume:ID, tree:ID or volume-range:ID:OFFSET:LENGTH, not %q",root)''')
replace('u := &ownerMarks{inline: func(sha [32]byte) bool { _, ok := s.packLookup(sha); return ok }}\n\trr, err := s.reachabilityScanOpts(reachOpts{owners: u})', '''u := &ownerMarks{inline: func(sha [32]byte) bool { _, ok := s.packLookup(sha); return ok }}
 for _,c:=range cfg.Classes {
  if r,ok:=parseProtVolumeRange(c.Root);ok {
   if u.protRanges==nil {u.protRanges=map[string][]protVolumeRange{}}
   u.protRanges[r.id]=append(u.protRanges[r.id],r)
  }
 }
 rr, err := s.reachabilityScanOpts(reachOpts{owners: u})''')
replace('u.recs.settle(u.sets)\n\tu.manSets.settle(u.sets)\n\tcl := &protClasses', '''// Project data against the exact immutable roots captured by this same scan.
 // No second generation lookup and no retention of all volume data extents.
 rangeErr:=s.protRangeData(u,rr.tbl)
 u.recs.settle(u.sets)
 u.manSets.settle(u.sets)
 cl := &protClasses''')
replace('complete: rr.OK() && !u.sets.over}', 'complete: rr.OK() && !u.sets.over && rangeErr==nil}')
replace('case u.sets.over:\n\t\tcl.why = "too many sets of owners"\n\t}', '''case u.sets.over:
  cl.why = "too many sets of owners"
 case rangeErr!=nil:
  cl.why = rangeErr.Error()
 }''')
replace('rs.Survives = protClassPromise(cfg, need)\n\t\tcov :=', '''rs.Survives = protClassPromise(cfg, need)
  if _,ok:=parseProtVolumeRange(c.Root);ok {rs.Survives += "; selected committed volume bytes and their map structure, not the entire volume"}
  cov :=''')
replace('vols := s.captureVolumes(nil)\n', '''var protRanges map[string][]protVolumeRange
 if o.owners!=nil {protRanges=o.owners.protRanges}
 vols := s.captureVolumesFor(nil,protRanges)
''')
replace('type volCapture struct {\n\troots', 'type volCapture struct {\n protRoots []*VolumeRoot // retained only for requested protection ranges\n roots')
replace('func (s *Store) captureVolumes(known map[string]volRootRefs) *volCapture {\n\tc :=', '''func (s *Store) captureVolumes(known map[string]volRootRefs) *volCapture {
 return s.captureVolumesFor(known,nil)
}
func (s *Store) captureVolumesFor(known map[string]volRootRefs, ranges map[string][]protVolumeRange) *volCapture {
 c :=''')
replace('c.roots = append(c.roots, volRootRefs{size: r.Size, key: key, refs: r.refs(), geo: r.geo})\n\t\t\tcommits[g]', '''c.roots = append(c.roots, volRootRefs{size: r.Size, key: key, refs: r.refs(), geo: r.geo})
   if len(ranges[vol])!=0 {c.protRoots=append(c.protRoots,r)}
   commits[g]''')
replace('type ownerMarks struct {\n\tname', '''type ownerMarks struct {
 protRanges map[string][]protVolumeRange
 protRoots []*VolumeRoot
 protNodes ownerPile // range ownership of map structure only
 name''')
replace('u.listOwn, u.listRows, u.nodes = ownerPile{}, ownerPile{}, ownerPile{}\n', '''u.listOwn, u.listRows, u.nodes = ownerPile{}, ownerPile{}, ownerPile{}
 if len(u.protRanges)>0 {u.protNodes=ownerPile{};u.protRoots=nil}
''')
replace('func (u *ownerMarks) typedRoots(c *volCapture) {\n\tif u == nil {\n\t\treturn\n\t}\n\tfor i := range c.roots', '''func (u *ownerMarks) typedRoots(c *volCapture) {
 if u==nil {return}
 if len(u.protRanges)>0 {u.protRoots=c.protRoots}
 for i := range c.roots''')
replace('u.logs[k.dir+"/"+id] = u.sets.push(0, owner, usageCurrent)\n\t\t}\n\t\tfor _, ref := range r.refs', '''u.logs[k.dir+"/"+id] = u.sets.push(0, owner, usageCurrent)
   if kind=="volume" && gen!="uncommitted" {
    for _,pr:=range u.protRanges[id] {
     if pr.off>=r.size {continue}
     rangeSet:=u.sets.push(0,u.owner(UsageRoot{Kind:"volume-range",ID:strings.TrimPrefix(pr.name,"volume-range:")}),class)
     for _,ref:=range r.refs {u.protNodes.add(ref.sum,rangeSet)}
    }
   }
  }
  for _, ref := range r.refs''')
replace('set := u.nodes.take(u.sets, sum)\n\tu.mark(tbl.find(sum), set)\n\tfor _, c := range p.nodes {', '''set := u.nodes.take(u.sets,sum)
 u.mark(tbl.find(sum),set)
 if len(u.protNodes)>0 {
  scope:=u.protNodes.take(u.sets,sum)
  if scope!=0 {
   u.mark(tbl.find(sum),scope)
   base,_:=p.split()
   for _,r:=range base {u.mark(tbl.find(r.sum),scope)}
   for _,r:=range p.nodes {u.protNodes.add(r.sum,scope)}
  }
 }
 for _, c := range p.nodes {''')
replace('// protClassify attributes every live record to its owners and gives each pack the strongest class among them.', '''// protRangeData adds only visible data rows within the selected committed ranges. The
// reachability walk already marks all structure, including patch bases, separately.
func (s *Store) protRangeData(u *ownerMarks,tbl *digestTable) error {
 for _,r:=range u.protRoots {
  if !slices.ContainsFunc(u.protRanges[r.Volume],func(q protVolumeRange)bool{return q.off<r.Size}) {continue}
  v,e:=s.volOpenView(r)
  if e!=nil {return fmt.Errorf("protect: captured volume %s range: %w",r.key(),e)}
  for _,q:=range u.protRanges[r.Volume] {
   end:=min(r.Size,q.end)
   if q.off>=end {continue}
   set:=u.sets.push(0,u.owner(UsageRoot{Kind:"volume-range",ID:strings.TrimPrefix(q.name,"volume-range:")}),usageCurrent)
   const window=1<<14
   for b,b1:=uint64(q.off)>>r.geo.blockLog,r.geo.blocks(end);b<b1; {
    at,ok,e:=v.next(b)
    if e!=nil {return fmt.Errorf("protect: captured volume %s range: %w",r.key(),e)}
    if !ok || at>=b1 {break}
    b=min(b1,at/window*window+window)
    rows,e:=v.rows(at,b)
    if e!=nil {return fmt.Errorf("protect: captured volume %s range: %w",r.key(),e)}
    for _,x:=range rows {
     if x.kind!=volData {continue}
     p:=tbl.find(x.sum)
     if p<0 || tbl.lens[p]!=int64(x.clen) {return fmt.Errorf("protect: captured volume %s range is outside the live closure",r.key())}
     u.mark(p,set)
    }
   }
  }
 }
 return nil
}

// protClassify attributes every live record to its owners and gives each pack the strongest class among them.''')
p=pathlib.Path(__file__).parent
(p/'candidate.go.part').write_text(s)
