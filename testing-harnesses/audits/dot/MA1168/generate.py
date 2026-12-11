from pathlib import Path
p=Path(__file__).resolve().parent
s=(p/'src/zeros3.go').read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('type packEncoding struct {','type packEncoding struct {\n ma1168Memo *ma1168Prepared')
one('type packCompressor struct {','type packCompressor struct {\n ma1168Memo *ma1168Prepared')
one('payload, codec := b.comp.encode(data)','''if c:=b.comp;c!=nil && c.ma1168Memo!=nil && !c.preset && !c.native && c.blockLog==0 && c.blk==nil {
  if item,ok:=c.ma1168Memo.items[sum];ok&&item.logical==len(data){
   payload:=item.payload;if item.codec==packCodecRaw{payload=data}
   b.addEncoded(sum,len(data),payload,item.codec)
   c.ma1168Memo.hits++;c.ma1168Memo.logical+=int64(len(data))
   return
  }
 }
 payload, codec := b.comp.encode(data)''')
one('opt repackOptions, res *RepackResult) []packUsage {\n\tconst probeRecords','opt repackOptions, res *RepackResult, prepared *ma1168Prepared) []packUsage {\n\tconst probeRecords')
one('freed := float64(u.Reclaimable)\n\t\tneed','var pending ma1168Prepared\n freed := float64(u.Reclaimable)\n\t\tneed')
one('out, _ := comp.encode(data)\n\t\t\t\tprobeIn','''out, codec := comp.encode(data)
 if prepared!=nil&&u.tier==tierHot{
  pending.add(e.sha,len(data),out,codec,prepared.cost)
 }
 probeIn''')
one('if freed >= need {\n\t\t\tkeep = append(keep, u)','if freed >= need {\n if prepared!=nil{prepared.accept(&pending)}\n\t\t\tkeep = append(keep, u)')
one('if opt.MinBenefit > 0 {\n\t\tsel = s.screenRepackBenefit(sel, live, opt, &res)','''var ma1168Memo *ma1168Prepared
 if ma1168Enabled.Load()&&!opt.DryRun&&opt.Compress&&opt.Recompress&&opt.BlockLog==0&&len(opt.Prefix)==0{
  ma1168Memo=new(ma1168Prepared)
 }
 if opt.MinBenefit > 0 {
  sel=s.screenRepackBenefit(sel,live,opt,&res,ma1168Memo)''')
one('enc := opt.encoding()\n\tif opt.Layout == layoutRecon','''enc:=opt.encoding()
 enc.ma1168Memo=ma1168Memo
 if ma1168Memo!=nil{defer func(){ma1168ReuseCount.Store(int64(ma1168Memo.hits));ma1168ReuseBytes.Store(ma1168Memo.logical);ma1168Retained.Store(ma1168Memo.cost)}()}
 if opt.Layout == layoutRecon''')
one('comp := newBlockCompressor(enc.Compress, enc.BlockLog)\n\tif comp != nil {','comp := newBlockCompressor(enc.Compress, enc.BlockLog)\n\tif comp != nil {\n comp.ma1168Memo=enc.ma1168Memo')
tag='func (s *Store) screenRepackBenefit('
one(tag,(p/'helper.go.txt').read_text()+'\n'+tag)
(p/'src/zeros3.go').write_text(s)
