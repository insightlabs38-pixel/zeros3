from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text();c=Path(__file__).with_name('candidate.txt').read_text()
def r(a,b,n=1):
 global s
 assert s.count(a)==n,(a[:100],s.count(a));s=s.replace(a,b)
r('journalSealFeature = "journalseal"','journalSealFeature = "journalseal"\n journalSealCRCFeature = "journalsealcrc"')
r('sealCodecFlate     = 1','sealCodecFlate     = 1\n sealCodecCRCFlate = 2')
r('e.codec != sealCodecFlate || b[29]','(e.codec != sealCodecFlate && (e.codec!=sealCodecCRCFlate||m.Run)) || b[29]')
a='// inflateSealBlockInto is inflateSealBlock reusing out\'s storage: the same'
r(a,c+a)
a='got, err := inflateInto(out[:e.logLen], comp, nil, int(e.logLen))'
r(a,'''limit:=int(e.logLen)
 if e.codec==sealCodecCRCFlate{if limit<journalHeaderSize+4{return nil,sealDamage("segment %s invalid compact length",name)};limit-=4}
 got, err := inflateInto(out[:e.logLen], comp, nil, limit)''')
a='if int64(len(got)) != e.logLen {\n\t\treturn nil, sealDamage("segment %s block at %d: %v", name, e.logOff, io.ErrUnexpectedEOF)'
r(a,'''if e.codec==sealCodecCRCFlate{
  // The inflater may return its own allocation for small margins; copy
  // back into the full logical buffer if necessary (overlap-safe).
  n:=copy(out[:e.logLen],got)
  got,err=sealExpandFrameCRC(out[:e.logLen],n)
  if err!=nil{return nil,sealDamage("segment %s block at %d: %v",name,e.logOff,err)}
 }
 '''+a)
r('fold            bool // fold whatever saves a third, however little that is','fold            bool // fold whatever saves a third, however little that is\n compactCRC bool // explicit compatibility choice for immutable ordinary seals')
r('s.writeSealSegment(dir, d.Store, at, seq, segEnd, limit, hs)','s.writeSealSegment(dir, d.Store, at, seq, segEnd, limit, hs,opt.compactCRC)')
r('segEnd, limit int64, hs *sealHasher) (m sealSegMeta','segEnd, limit int64, hs *sealHasher, compactCRC ...bool) (m sealSegMeta')
a='comp := &bytes.Buffer{}\n\tzw, _ := flate.NewWriter(comp, sealFlateLevel)'
r(a,'''comp := &bytes.Buffer{}
 var alt bytes.Buffer
 var crcScratch []byte
 useCRC:=len(compactCRC)>0&&compactCRC[0]
 zw, _ := flate.NewWriter(comp, sealFlateLevel)''')
a='''if _, err := tmp.Write(comp.Bytes()); err != nil {
			return err
		}
		e := sealIndexEntry{logOff: at - int64(block.Len()), logLen: int64(block.Len()), compOff: compAt,
			compLen: int64(comp.Len()), codec: sealCodecFlate, crc: crc32.Checksum(block.Bytes(), castagnoliTable)}'''
r(a,'''payload:=comp.Bytes()
        codec:=byte(sealCodecFlate)
        if useCRC{
            var err error
            crcScratch,err=sealStripFrameCRC(block.Bytes(),crcScratch);if err!=nil{return err}
            if block.Len()-len(crcScratch)>=256{
                alt.Reset();zw.Reset(&alt)
                if _,err=zw.Write(crcScratch);err!=nil{return err}
                if err=zw.Close();err!=nil{return err}
                if comp.Len()-alt.Len()>max(32,comp.Len()/100){
                    if err=s.ensureFeature(journalSealCRCFeature);err!=nil{return err}
                    payload,codec=alt.Bytes(),sealCodecCRCFlate
                }
            }
        }
        if _,err:=tmp.Write(payload);err!=nil{return err}
        e:=sealIndexEntry{logOff:at-int64(block.Len()),logLen:int64(block.Len()),compOff:compAt,
          compLen:int64(len(payload)),codec:codec,crc:crc32.Checksum(block.Bytes(),castagnoliTable)}''')
a='func sealJournalStoreFold(root string, upgrade, fold bool, min int64) (SealCommandReport, error) {'
r(a,a+'''\n return sealJournalStoreProfile(root,upgrade,fold,false,min)
}
func sealJournalStoreProfile(root string,upgrade,fold,compactCRC bool,min int64)(SealCommandReport,error){''')
r('s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: min, fold: fold})','s.sealJournal(sealOptions{limit:end,limitSeq:int64(seq),min:min,fold:fold,compactCRC:compactCRC})')
r('rep, err := sealJournalStoreFold(*root, *upgrade, *fold, *minBytes)','rep, err := sealJournalStoreProfile(*root,*upgrade,*fold,*compactCRC,*minBytes)')
r('fold := fs.Bool("fold", false, "adopt folding (DF144) on a store that predates it, and fold now whatever saves a third: superseded roots go, retained versions stay; builds before DF144 then refuse the store")','''fold := fs.Bool("fold", false, "adopt folding (DF144) on a store that predates it, and fold now whatever saves a third: superseded roots go, retained versions stay; builds before DF144 then refuse the store")
 compactCRC:=fs.Bool("compact-crc",false,"use size-selected derived frame CRC coding for sealed history; older builds then refuse the store until unseal")''')
r('return f == journalSealFeature || f == journalFoldFeature ||','return f == journalSealFeature || f == journalSealCRCFeature || f == journalFoldFeature ||')
r('x != journalSealFeature && x != journalGroupFeature','x != journalSealFeature && x != journalSealCRCFeature && x != journalGroupFeature')
r('x != journalSealFeature && x != journalCompactFeature','x != journalSealFeature && x != journalSealCRCFeature && x != journalCompactFeature')
p.write_text(s)
