from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
alt=(p.parent/'ma1459/src/ma1459_encode_test.go').read_text()
a=alt.index('func ma1459CapacityAndFirstDigest(')
s=alt[a:].replace('ma1459CapacityAndFirstDigest','ma1462CapEncode',1)
h='func (s *Store) marshalManifest(man manifestV1)'
q=t.index(h)
t=t[:q]+s+'\nvar ma1462Exact bool\n\n'+t[q:]
h='encode, feature = encodeCompactManifest, manifestCompactFeature'
assert t.count(h)==1
t=t.replace(h,h+'\n if ma1462Exact {encode=ma1462CapEncode}')
(p/'src/zeros3.go').write_text(t)
