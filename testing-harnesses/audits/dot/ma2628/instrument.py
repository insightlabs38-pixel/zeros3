from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
k='if st.p.desc.Authoritative && st.p.wouldTransferBytes > 0 &&'
assert s.count(k)==1
s=s.replace(k,'if ma2628OpportunismEnabled && st.p.desc.Authoritative && st.p.wouldTransferBytes > 0 &&')
k='func (st *authReplStep) prepare(cfg namespaceReplicateConfig'
assert s.count(k)==1
s=s.replace(k,'var ma2628OpportunismEnabled = true\n\n'+k)
Path(sys.argv[2]).write_text(s)
