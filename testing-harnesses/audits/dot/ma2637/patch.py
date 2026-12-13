from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='planNativeReplWindow(cfg, w)'
assert s.count(old)==2
s=s.replace(old,'planNativeReplWindow(cfg, dst, w)')
old='func planNativeReplWindow(cfg namespaceReplicateConfig, w *nativeReplWindow)'
assert s.count(old)==1
s=s.replace(old,'func planNativeReplWindow(cfg namespaceReplicateConfig, dst syncDiscoveryResponse, w *nativeReplWindow)')
i=s.index('func planNativeReplWindow(')
j=s.index('func runNativeReplWindow(',i)
m=s[i:j]
old='			commit.ExpectedETag = previous.ETag'
assert m.count(old)==1
m=m.replace(old,old+'''
			if dst.CommitExpectedVersion {
				if previous.VersionID == "" {
					markFailure(i, errors.New("native replication destination omitted its version"))
					continue
				}
				commit.ExpectedVersion = previous.VersionID
			}
			if dst.CommitExpectedPublication {
				if previous.PublicationSequence == 0 {
					markFailure(i, errors.New("native replication destination omitted its publication sequence"))
					continue
				}
				commit.ExpectedPublication = previous.PublicationSequence
			}''')
Path(sys.argv[2]).write_text(s[:i]+m+s[j:])
