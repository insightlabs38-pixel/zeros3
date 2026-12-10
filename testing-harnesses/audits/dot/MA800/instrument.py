from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func repZSReplayFrom(');b=s.index('type repZScountReader',a)
seg=s[a:b].replace('var buf []byte','var buf, ledger []byte',1)
old='''			buf, err = readPlain(poff, int(k.DecLen))'''
new='''			if ma800Mode&1!=0 {
				buf=repZSfitBuf(buf,int(k.DecLen))
				if _,e:=plain.ReadAt(buf,poff);e!=nil {
					return rs, fmt.Errorf("%w: semantic plaintext at %d: %v", repZSErrMismatch, poff, e)
				}
			}else{
				buf,err=readPlain(poff,int(k.DecLen))
			}'''
assert seg.count(old)==1;seg=seg.replace(old,new)
old='			rs.SkelBytes += len(k.appendTo(nil))'
new='''			if ma800Mode&2!=0{
				ledger=k.appendTo(ledger[:0])
				rs.SkelBytes+=len(ledger)
			}else{
				rs.SkelBytes+=len(k.appendTo(nil))
			}'''
assert seg.count(old)==1
p.unlink();p.write_text(s[:a]+'var ma800Mode int\n\n'+seg.replace(old,new)+s[b:])
