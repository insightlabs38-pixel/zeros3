from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func (s *Store) planBundleSnapshotFrame(")
b=s.index("// writeBundleManifestRecords",a)
v=s[a:b]
old="for _, r := range sp.refs {"
assert v.count(old)==1
v=v.replace(old,"""type verifiedVector struct { objectSHA string; chunks []chunkRef }
 var recent [2]verifiedVector
 memo:=len(sp.refs)>=128
 memoHits:=0
 for i,r:=range sp.refs{""",1)
old="""if sp.plan, err = appendManifestChunks(sp.plan, m); err != nil {
			return sp, err
		}"""
assert v.count(old)==1
v=v.replace(old,"""q:=int64(len(m.Chunks))
  if sp.occurrences>int64(maxBundleChunkOccurrences)-q{
   return sp,bundleErr("snapshot references more than %d chunk occurrences",maxBundleChunkOccurrences)
  }
  sp.occurrences+=q
  // All UUID, SHA, schema, and chunk checks have already run. An
  // exact earlier vector cannot add any new dependencies. Keep only
  // two bounded prior vectors; a matching object hash alone is not
  // sufficient to skip a list.
  if memo&&i==32&&memoHits<2{memo=false;recent=[2]verifiedVector{}}
  if memo&&len(m.Chunks)>=8&&len(m.Chunks)<=4096{
   if m.ObjectSHA256==recent[0].objectSHA&&slices.Equal(recent[0].chunks,m.Chunks){memoHits++;continue}
   if m.ObjectSHA256==recent[1].objectSHA&&slices.Equal(recent[1].chunks,m.Chunks){
    recent[0],recent[1]=recent[1],recent[0]
    memoHits++
    continue
   }
   recent[1],recent[0]=recent[0],verifiedVector{m.ObjectSHA256,m.Chunks}
  }
  if sp.plan,err=appendManifestChunks(sp.plan,m);err!=nil{return sp,err}""",1)
old="sp.occurrences = int64(len(sp.plan))"
assert v.count(old)==1
p.write_text(s[:a]+v.replace(old,"",1)+s[b:])
