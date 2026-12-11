from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1405/src/zeros3.go').read_text()
a='var ma1405SizedProof atomic.Bool'
assert s.count(a)==1
s=s.replace(a,a+'\nvar ma1407Borrow atomic.Bool')
i=s.index('func verifyPackFileSeed(')
a='payload:=make([]byte,storedCap)'
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''var payload []byte
    borrow:=ma1407Borrow.Load()
    if !borrow{payload=make([]byte,storedCap)}''',1)
i=s.index('func verifyPackFileSeed(')
a='''		buf := payload[:e.stored]
		if _, err := io.ReadFull(r, buf); err != nil {'''
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''        borrowed:=borrow&&int(e.stored)<=r.Size()
        var buf []byte
        var eRead error
        if borrowed{
          buf,eRead=r.Peek(int(e.stored))
          if len(buf)>0&&errors.Is(eRead,io.EOF){eRead=io.ErrUnexpectedEOF}
        }else{
          if payload==nil{payload=make([]byte,storedCap)}
          buf=payload[:e.stored]
          _,eRead=io.ReadFull(r,buf)
        }
        if err:=eRead;err!=nil{''',1)
i=s.index('logical, err := decodePackPayloadD(e.codec, buf, e.logical, e.sha, decoded, dicts, true)',s.index('func verifyPackFileSeed('))
a='''			continue
		}
		if accept != nil && !accept(e, logical, buf) {
			return info, nil, errPackNeedsRewrite
		}
	}'''
assert s[i:].count(a)==1
s=s[:i]+s[i:].replace(a,'''            if borrowed{_,_=r.Discard(len(buf))}
			continue
		}
		if accept != nil && !accept(e, logical, buf) {
			return info, nil, errPackNeedsRewrite
		}
        if borrowed{_,_=r.Discard(len(buf))}
	}''',1)
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1405/src/ma1405_pack_proof_test.go').read_text().replace('MA1405','MA1407').replace('ProofBuffers','ProofBorrow')
t=t.replace('defer ma1405SizedProof.Store(false)','defer ma1405SizedProof.Store(false)\n defer ma1407Borrow.Store(false)')
t=t.replace('for slot := range 2 {','for slot := range 3 {').replace('mode := (pair + slot) % 2','mode := (pair + slot) % 3')
t=t.replace('ma1405SizedProof.Store(mode == 1)','ma1405SizedProof.Store(mode>0)\n ma1407Borrow.Store(mode==2)')
assert 'mode := (pair + slot) % 3' in t
(p/'src/ma1407_pack_proof_test.go').write_text(t)
