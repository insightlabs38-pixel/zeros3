from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='func decodeTxnUnitMAC(mac hash.Hash, store [16]byte, b []byte) (txnUnit, bool) {'
assert s.count(p)==1
s=s.replace(p,p+'''
    var got [sha256.Size]byte
    return ma3412DecodeTxnUnitMAC(mac,store,b,&got)
}

func ma3412DecodeTxnUnitMAC(mac hash.Hash, store [16]byte, b []byte, got *[sha256.Size]byte) (txnUnit, bool) {''')
p='''	var got [sha256.Size]byte
	if !hmac.Equal(mac.Sum(got[:0]), sum) {'''
assert s.count(p)==1
s=s.replace(p,'''	if !hmac.Equal(mac.Sum(got[:0]), sum) {''')
i=s.index('func readTxnUnits(');j=s.index('// txnReadGap and txnReadWindow',i)
v=s[i:j]
p='''	total := 0
	for _, i := range units {
		total += int(entries[i].stored)
	}'''
assert v.count(p)==1
v=v.replace(p,'''	mode:=ma3412UnitTrial.Load()
	total := 0
	for _, i := range units {
        n:=int(entries[i].stored)
        if mode&1!=0{n=max(0,n-txnFixedBytes)}
		total += n
	}''')
p='''	mac := hmac.New(sha256.New, key)
	var win []byte'''
assert v.count(p)==1
v=v.replace(p,'''	mac := hmac.New(sha256.New, key)
    var digest [sha256.Size]byte
	var win []byte''')
p='''			at := len(arena)
			arena = append(arena, win[int64(e.off)-lo:int64(e.off)-lo+int64(e.stored)]...)
			if u, ok := decodeTxnUnitMAC(mac, tag, arena[at:]); ok {
				out = append(out, u)
			}'''
assert v.count(p)==1
v=v.replace(p,'''            slice:=win[int64(e.off)-lo:int64(e.off)-lo+int64(e.stored)]
            if mode&1==0 {
                at:=len(arena)
                arena=append(arena,slice...)
                slice=arena[at:]
            }
            var u txnUnit
            var ok bool
            if mode&2!=0{
                u,ok=ma3412DecodeTxnUnitMAC(mac,tag,slice,&digest)
            }else{
                u,ok=decodeTxnUnitMAC(mac,tag,slice)
            }
            if ok{
                if mode&1!=0{
                    start:=len(arena)
                    arena=append(arena,u.tail...)
                    pivot:=len(arena)
                    arena=append(arena,u.frames...)
                    end:=len(arena)
                    u.tail,u.frames=arena[start:pivot:pivot],arena[pivot:end:end]
                }
                out=append(out,u)
            }''')
b.write_text(s[:i]+'var ma3412UnitTrial atomic.Int32\n\n'+v+s[j:])
