from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'recovery-df6970/src/zeros3.go').read_text()
lab=(r/'ma1155/src/zeros3.go').read_text()
def grab(text,name):
 a=text.index('func '+name+'(')
 return text[a:text.index('\n}',a)+2]
old=grab(s,'decodePutV2Fast')
oldJSON=grab(s,'decodePutV2JSON')
scanner=grab(lab,'ma1155Fast').replace('ma1155Fast','decodePutV2FastTo').replace(', mode int','').replace('mode&1 != 0','prev != nil').replace('mode&2 != 0','prev != nil')
projection=grab(lab,'ma1155JSON').replace('ma1155JSON','decodePutV2Projected').replace(', mode int','').replace('ma1155Fast(b, &p, &prev, in, mode)','decodePutV2FastTo(b, &p, &prev, in)')
assert 'mode' not in projection and 'mode' not in scanner
wrapper='''func decodePutV2Fast(b []byte, p *journalPutPayloadV2, in *strIntern) bool {
 _,_,ok:=decodePutV2FastTo(b,p,nil,in)
 return ok
}
'''
debug=old.replace('decodePutV2Fast','ma1163StockFast')+'\n\n'+oldJSON.replace('decodePutV2JSON','ma1163StockJSON').replace('decodePutV2Fast','ma1163StockFast')
s=s.replace(old,wrapper+'\n'+scanner+'\n\n'+projection+'\n\n'+debug,1)
old='''if p, err = decodePutV2JSON(rec.payload, s.replayIn); err != nil {
				return fmt.Errorf("seq %d: %w", rec.seq, err)
			}'''
assert s.count(old)==1
s=s.replace(old,'''if !ma1163Mode.Load(){
 p,err=ma1163StockJSON(rec.payload,s.replayIn)
 }else if len(rec.payload)>=640{
 p,prev,hasPrev,ck,err=decodePutV2Projected(rec.payload,s.replayIn)
 prevHex=hasPrev
 }else{
 p,err=decodePutV2JSON(rec.payload,s.replayIn)
 }
 if err!=nil{return fmt.Errorf("seq %d: %w",rec.seq,err)}''',1)
(p/'src/zeros3.go').write_text(s)
t=(r/'ma1160/receipt_test.go').read_text().replace('ma1160','ma1163').replace('MA1160','MA1163').replace('atomic.Int32','atomic.Bool').replace('ma1163Mode.Store(0)','ma1163Mode.Store(false)').replace('[4][4]int32{{0,1,2,3},{1,2,3,0},{2,3,0,1},{3,0,1,2}}','[6][2]bool{{false,true},{true,false},{false,true},{true,false},{false,true},{true,false}}').replace('variant=%d','variant=%v')
(p/'src/ma1163_test.go').write_text(t)
