from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b)
rep('func decodeTxnUnit(key []byte, store [16]byte, b []byte) (txnUnit, bool) {','''var ma1644Experiment int

func decodeTxnUnit(key []byte, store [16]byte, b []byte) (txnUnit, bool) {
	return decodeTxnUnitMAC(key,store,b,nil)
}

func decodeTxnUnitMAC(key []byte, store [16]byte, b []byte, mac hash.Hash) (txnUnit,bool) {''')
a=s.index('func decodeTxnUnitMAC(')
b=s.index('\nfunc txnKeyPath(',a)
chunk=s[a:b]
old='\tmac := hmac.New(sha256.New, key)'
assert chunk.count(old)==1
chunk=chunk.replace(old,'''	if mac==nil{
		mac=hmac.New(sha256.New,key)
	}else{
		mac.Reset()
	}''')
s=s[:a]+chunk+s[b:]
a=s.index('func txnRedo(');b=s.index('// txnSharedView',a)
chunk=s[a:b]
assert chunk.count('\tk := -1\n')==1 and chunk.count('got := make([]byte, len(u.frames))')==1
chunk=chunk.replace('\tk := -1\n','\tk := -1\n\tvar compare []byte\n').replace('got := make([]byte, len(u.frames))','''var got []byte
			if ma1644Experiment&1 != 0 {
				compare=slices.Grow(compare[:0],len(u.frames))[:len(u.frames)]
				got=compare
			} else {
				got=make([]byte,len(u.frames))
			}''')
s=s[:a]+chunk+s[b:]
a=s.index('func readTxnUnits(');b=s.index('\n// ====',a)
chunk=s[a:b]
assert chunk.count('var out []txnUnit')==1 and chunk.count('if u, ok := decodeTxnUnit(key, tag, data); ok {')==1
chunk=chunk.replace('var out []txnUnit','var out []txnUnit\n\tvar verifier hash.Hash').replace('if u, ok := decodeTxnUnit(key, tag, data); ok {','''if ma1644Experiment&2!=0 && verifier==nil {
			verifier=hmac.New(sha256.New,key)
		}
		if u, ok := decodeTxnUnitMAC(key, tag, data,verifier); ok {''')
s=s[:a]+chunk+s[b:]
p.write_text(s)
