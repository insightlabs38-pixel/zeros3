from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1057/src/zeros3.go').read_text()
o='func ncNumcoreNRCEncode(d ncNumcoreDType, resid, pred []byte) []byte {'
assert s.count(o)==1
s=s.replace(o,o+'\n if ma1059Mode.Load()==0{return ma1057BeforeEncode(d,resid,pred)}',1)
o='func ncNumcoreNRCDecode(d ncNumcoreDType, payload, pred []byte, n int) ([]byte, error) {'
assert s.count(o)==1
s=s.replace(o,o+'\n if ma1059Mode.Load()==0{return ma1057BeforeDecode(d,payload,pred,n)}',1)
(p/'src'/'zeros3.go').write_text(s)
