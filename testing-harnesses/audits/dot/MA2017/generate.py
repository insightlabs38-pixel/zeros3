from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
anchor="rr, err := s.remoteRecall(nil, true)\n\trep.RecalledPacks"
assert s.count(anchor)==1
helper="""var ma2017RestoreHook func(*Store) (RemoteRecallReport, error)

func ma2017Dispatch(s *Store) (RemoteRecallReport, error) {
 if ma2017RestoreHook != nil {return ma2017RestoreHook(s)}
 return s.remoteRecall(nil,true)
}

"""
i=s.index("// RemoteCollectReport describes")
s=s[:i]+helper+s[i:]
s=s.replace(anchor,anchor.replace("s.remoteRecall(nil, true)","ma2017Dispatch(s)"))
p.write_text(s)

a=Path("ma1991/df79-bounded-grouped-local-restore.patch").read_text()
a="\n".join(x[1:] for x in a.splitlines() if x.startswith("+") and not x.startswith("+++"))
i=a.index("type restoreRecallMember"); j=a.index("type restoreRecallPayload"); k=a.index("// remoteRecallForRestore")
support=a[i:j]
support=support[:support.index("type restoreRecallCursor")]
support+=Path("ma2017/cursor.go.txt").read_text()+"\n"+a[j:k]
support=support.replace("restoreRecall","ma2017Recall").replace("RestoreRecall","MA2017Recall")
Path("ma2017/ma2017_support_test.go").write_text("package main\nimport (\"bytes\";\"cmp\";\"context\";\"io\";\"os\";\"slices\";\"sync\")\n"+support)
