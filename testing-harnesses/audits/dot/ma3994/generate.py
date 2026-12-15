from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func projectionChangedKeys(');j=s.index('type projectionCacheEntry',i)
p=s[i:j]
x='''if _, err := decodeJournalBinPut(rec.payload, &p); err != nil {
					return err
				}'''
assert p.count(x)==1
p=p.replace(x,'''var err error
                if ma3994Mode==0{_,err=decodeJournalBinPut(rec.payload,&p)}else{
                   var prev journalArchivedVersionPayload
                   var prevSum [32]byte
                   _,_,err=decodeJournalBinPutTo(rec.payload,&p,&prev,&prevSum,nil,nil)
                }
                if err!=nil{return err}''')
x='''p, err := decodeJournalBinDelete(rec.payload)
				if err != nil {
					return err
				}'''
assert p.count(x)==1
p=p.replace(x,'''var p journalDeleteObjectPayloadV2
                var err error
                if ma3994Mode==0{p,err=decodeJournalBinDelete(rec.payload)}else{
                  _,err=decodeJournalBinDeleteTo(rec.payload,&p,nil,nil)
                }
                if err!=nil{return err}''')
b.write_text(s[:i]+p+s[j:])
