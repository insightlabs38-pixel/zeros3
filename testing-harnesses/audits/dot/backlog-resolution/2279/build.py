from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text()
a=p.index('func consumeFeed(ctx context.Context')
b=p.index('// checkFeedConsumer',a)
s=p[a:b]
old='''	if since > 0 || st.p.Offset != pub.at {
		if err := pub.publish(); err != nil {
			return res, err
		}
	}
	res.Offset, res.Counts = st.p.Offset, st.p.Counts'''
new='''	// A scoped feed cannot contain its consumer's own typed-root commit.
	// Publishing solely to advance across that one commit makes every idle
	// invocation produce another identical generation. Bound the durable
	// cursor lag to one commit without dropping any observed event. If more
	// unrelated commits arrive, publish the checkpoint as before. Whole-store
	// feeds do include typed roots; preserve their existing semantics.
	if bucket != "" && since == 0 && st.p.Offset >= pub.at && st.p.Offset-pub.at <= 1 {
		res.Offset, res.Counts = pub.at, st.p.Counts
		return res, nil
	}
	if since > 0 || st.p.Offset != pub.at {
		if err := pub.publish(); err != nil {
			return res, err
		}
	}
	res.Offset, res.Counts = st.p.Offset, st.p.Counts'''
assert s.count(old)==1
Path(sys.argv[2]).write_text(p[:a]+s.replace(old,new)+p[b:])
