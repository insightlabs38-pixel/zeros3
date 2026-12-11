from pathlib import Path
p=Path(__file__).resolve().parent/'edit'/'zeros3.go'
s=p.read_text()
a=s.index('func lzrcWorthTrying('); b=s.index('// encodeNative writes',a)
t=s[a:b]
x='''	n := float64(len(b))
	var bitsTotal float64
	for _, k := range h {'''
y='''	n := float64(len(b))
	var bitsTotal float64
	if len(b) == 1<<nativeBlockLog {
		for _,k := range h {
			if k == 0 {
				continue
			}
			if k < uint32(len(lzrcFullEntropyTerms)) {
				bitsTotal -= lzrcFullEntropyTerms[k]
			} else {
				bitsTotal -= float64(k) * math.Log2(float64(k)/n)
			}
		}
		return bitsTotal/n < 7.9
	}
	for _, k := range h {'''
assert t.count(x)==1
t=t.replace(x,y)
head='''// lzrcFullEntropyTerms reuses exact terms for a full native block. A
// partial block or an uncommon high count uses the original calculation.
var lzrcFullEntropyTerms = func() (terms [512]float64) {
	n := float64(int(1)<<nativeBlockLog)
	for i:=1;i<len(terms);i++ {
		terms[i] = float64(i)*math.Log2(float64(i)/n)
	}
	return
}()

'''
p.write_text(s[:a]+head+t+s[b:])
