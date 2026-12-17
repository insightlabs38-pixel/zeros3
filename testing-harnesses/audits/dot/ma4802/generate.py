"""Add a test-only budget for best-effort snapshot session cleanup."""
from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q="""	_, _, _ = cfg.signAndDo(context.Background(), http.MethodDelete, zeros3SnapshotSessionPath+"?"+q.Encode(), nil, nil)"""
r="""	ctx := context.Background()
	if snapshotCloseBudgetMA4802 > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, snapshotCloseBudgetMA4802)
		defer cancel()
	}
	_, _, _ = cfg.signAndDo(ctx, http.MethodDelete, zeros3SnapshotSessionPath+"?"+q.Encode(), nil, nil)"""
assert s.count(q)==1
b.write_text(s.replace(q,r)+"\nvar snapshotCloseBudgetMA4802 time.Duration\n")
