import sys,pathlib
p=pathlib.Path(sys.argv[1]);s=p.read_text();anchor='// ---- operations --------------------------------------------------------------------------\n\n// GraphRef names a vertex or an edge:'
assert s.count(anchor)==1
v='''// GraphTopologyChange is a changed stable edge identity in a topology diff.
// Place is the canonical edge key. Added is false for an edge removed.
// Edge contains only the ID, type and endpoints, not key or property values.
type GraphTopologyChange struct {
 Place string
 Added bool
 Edge GraphEdge
}

// GraphTopologyDiff calls fn for topology additions and removals between two
// immutable generations of the same graph, in edge key order. Property-only
// changes are irrelevant here; GraphDiff continues to report them. After is
// an edge place previously returned by this API (or empty). GraphStop may
// terminate the scan successfully. An edge moved to other endpoints is two
// changes, exactly as in GraphDiff.
func GraphTopologyDiff(a, b *GraphReader, after string, fn func(GraphTopologyChange) error) error {
 if a.rd.s != b.rd.s || a.rd.root.ID != b.rd.root.ID {
  return gphErr("topology compares generations of one graph in one store")
 }
 if after != "" {
  if after[:1] != gphPartEdge {
   return gphErr("after is no edge place")
  }
  if _, err := gphLinkOf(after); err != nil {
   return gphErr("after is no edge place")
  }
 }
 from, err := gphAfter(after, gphPartEdge)
 if err != nil { return err }
 defer a.rd.s.beginRead()()
 d := a.rd.s.idxDiffFrom(a.rd.root.tree, b.rd.root.tree, from)
 for {
  k, x, y, ok := d.next()
  if !ok || k[:1] > gphPartEdge { break }
  if k < from { continue }
  if x != nil && y != nil { continue }
  if x == nil && y == nil { return gphBad("empty topology difference") }
  l, err := gphLinkOf(k)
  if err != nil { return err }
  g := a
  added := x == nil
  if added { g = b }
  ch := GraphTopologyChange{Place:k, Added:added}
  if err = g.link(l, &ch.Edge); err != nil { return err }
  if err = fn(ch); err != nil { return gphStopped(err) }
 }
 return d.err
}

'''
p.write_text(s.replace(anchor,v+anchor,1))
