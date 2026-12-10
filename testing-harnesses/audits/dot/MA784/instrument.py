from pathlib import Path
p=Path(__file__).parent/'source'/'zeros3.go';s=p.read_text()
a=s.index('func hcLz4z3DecodeH(');b=s.index('func hcLz4z3_extLen(',a);old=s[a:b]
f='func hcLz4z3DecodeH(block, hist []byte, want int, lim hcLz4z3Limits) ([]byte, []hcLz4z3Seq, error) {'
assert old.count(f)==1
f2='''func hcLz4z3DecodeH(block, hist []byte, want int, lim hcLz4z3Limits) ([]byte, []hcLz4z3Seq, error) {
	return ma784DecodeMode(block,hist,want,lim,nil,true)
}
func ma784DecodeMode(block,hist []byte,want int,lim hcLz4z3Limits,scratch []byte,keep bool) ([]byte,[]hcLz4z3Seq,error) {'''
s1=old.replace(f,f2)
s1=s1.replace('out := make([]byte, nh, nh+max(want, 0))', '''var out []byte
	if cap(scratch)>=nh+max(want,0) && scratch!=nil {
		out=scratch[:nh]
	}else{
		out=make([]byte,nh,nh+max(want,0))
	}''')
s1=s1.replace('var seqs []hcLz4z3Seq','var seqs []hcLz4z3Seq\n\tcount:=0')
s1=s1.replace('if len(seqs) >= lim.MaxSeqs','if count >= lim.MaxSeqs')
s1=s1.replace('seqs = append(seqs, hcLz4z3Seq{Lit: lit})','if keep { seqs = append(seqs, hcLz4z3Seq{Lit: lit}) }')
s1=s1.replace('seqs = append(seqs, hcLz4z3Seq{Lit: lit, Match: ml, Off: off})','count++\n\t\tif keep { seqs = append(seqs, hcLz4z3Seq{Lit: lit, Match: ml, Off: off}) }')
assert s1.count('if keep')==2 and 'if count >= lim.MaxSeqs' in s1
p.unlink();p.write_text(s[:a]+s1+s[b:])
