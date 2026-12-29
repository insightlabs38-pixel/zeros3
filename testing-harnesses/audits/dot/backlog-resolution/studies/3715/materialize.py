import pathlib,sys,re
p=pathlib.Path(__file__).parent;s=pathlib.Path(sys.argv[1]).read_text();a=s.index('func protEncodePack(');b=s.index('\n// ---- reading sets',a);f=s[a:b]
f=f.replace('func protEncodePack(','func protEncodePackRank3715(mode string,',1)
needle='''		start := int(binary.BigEndian.Uint64(raw[:8]) % uint64(max(1, n)))'''
assert f.count(needle)==1
f=f.replace(needle,needle+'''
        var ranked []int
        if mode=="hash"{
            type entry struct{i int;score [32]byte}
            ranks:=make([]entry,n)
            for j:=range n{var key [36]byte;copy(key[:32],raw[:]);binary.BigEndian.PutUint32(key[32:],uint32(j));ranks[j]=entry{1+j,sha256.Sum256(key[:])}}
            slices.SortFunc(ranks,func(a,b entry)int{return bytes.Compare(a.score[:],b.score[:])})
            for _,q:=range ranks{ranked=append(ranked,q.i)}
        }
        if mode=="adaptive"{
            // Advisory rotation: affine permutation for prime domain counts;
            // low-cost SHA-seeded integer shuffle for other counts. No proof
            // or content identity is replaced by the integer generator.
            prime:=n>1
            for d:=2;d*d<=n;d++{if n%d==0{prime=false;break}}
            if prime{
                stride:=1+int(binary.BigEndian.Uint64(raw[8:16])%uint64(n-1))
                for i:=range n{ranked=append(ranked,1+(start+stride*i)%n)}
            }else{
                for i:=range n{ranked=append(ranked,i+1)}
                state:=binary.BigEndian.Uint64(raw[8:16])
                next:=func()uint64{state+=0x9e3779b97f4a7c15;v:=state;v=(v^(v>>30))*0xbf58476d1ce4e5b9;v=(v^(v>>27))*0x94d049bb133111eb;return v^(v>>31)}
                for i:=n-1;i>0;i--{
                    bound:=uint64(i+1);rem:=(-bound)%bound;var v uint64
                    for{v=next();if rem==0||v < -rem{break}}
                    j:=int(v%bound);ranked[i],ranked[j]=ranked[j],ranked[i]
                }
            }
        }
        var offsets []int
        if mode=="cyclic"{switch n{case 7:offsets=[]int{0,2,6};case 19:offsets=[]int{0,6,9,10,12,17};case 24:offsets=[]int{0,3,9,13,14,15,17,21,22};default:return errors.New("unqualified reference geometry")}}
''',1)
needle='''			for t := range n {
				if c := 1 + (start+j+t)%n; !busy[c] && (at < 0 || loads[p.all[c].group] < loads[p.all[at].group]) {
					at = c
				}
			}'''
assert f.count(needle)==1
f=f.replace(needle,'''            order:=ranked
            if mode=="cyclic"{
                for t:=range len(offsets){order=append(order,1+(start+offsets[(j+t)%len(offsets)])%n)}
                for t:=range n{c:=1+(start+t)%n;if !slices.Contains(order,c){order=append(order,c)}}
            }
            for _,c:=range order{if !busy[c]&&(at<0||loads[p.all[c].group]<loads[p.all[at].group]){at=c}}
''',1)
imports={'bytes':'bytes','errors':'errors','os':'os','filepath':'path/filepath','fmt':'fmt','sha256':'crypto/sha256','binary':'encoding/binary','hex':'encoding/hex','slices':'slices'}
p.joinpath('stock_oracle_test.go').write_text('package main\nimport('+';'.join('"'+v+'"' for k,v in imports.items() if re.search(r'\b'+k+r'\.',f))+')\n'+f)
