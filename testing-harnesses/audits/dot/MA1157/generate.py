from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'ma1155/src/zeros3.go').read_text()
a='''if p, err = decodePutV2JSON(rec.payload, s.replayIn); err != nil {
				return fmt.Errorf("seq %d: %w", rec.seq, err)
			}
			sum, err = decodeHexSHA256(p.ManifestSHA256)
			if p.Previous != nil {
				prev, hasPrev, prevHex = *p.Previous, true, true
			}'''
assert s.count(a)==1
b='''if ma1157Replay.Load(){
 p,prev,hasPrev,ck,err=ma1155JSON(rec.payload,s.replayIn,3)
 if err!=nil{return fmt.Errorf("seq %d: %w",rec.seq,err)}
 prevHex=hasPrev
 sum,err=decodeHexSHA256(p.ManifestSHA256)
 }else{
 '''+a+'\n}'
(p/'src/zeros3.go').write_text(s.replace(a,b,1))
