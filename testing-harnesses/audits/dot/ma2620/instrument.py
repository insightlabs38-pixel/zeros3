from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old=Path(sys.argv[2]).read_text()
key='func replicateAuthorityPipelined(cfg namespaceReplicateConfig, session *syncSession, objects []xmlContent, result *nsReplicateResult) {'
i=old.index(key);j=old.index('// stale reports',i)
other=old[i:j].replace('replicateAuthorityPipelined','replicateAuthorityUngatedTest')
assert other.count('st.prepare(cfg, session)')==1
other=other.replace('st.prepare(cfg, session)','if st.planPrefix(cfg, session) { st.prepareClosure() }')
assert s.count(key)==1
s=s.replace(key,'''var ma2620OrderedAdmission = true

'''+other+key+'''
	if !ma2620OrderedAdmission {
		replicateAuthorityUngatedTest(cfg, session, objects, result)
		return
	}
''')
Path(sys.argv[3]).write_text(s)
