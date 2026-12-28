from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a='''\t\tgroups := map[string][]int32{}
\t\tfor i, nd := range g.nodes {'''
b='''\t\tgroups := map[string][]int32{}
\t\tvar reordered []int32
\t\tfor i, nd := range g.nodes {'''
# Match only the family function, not other map users.
start=s.index('func (g *rgGraph) zn7FamilyNear('); end=s.index('// DF116 test controls:',start)
part=s[start:end]; assert part.count(a)==1;part=part.replace(a,b)
a='''\t\t\tgroups[k] = append(groups[k], int32(i))
'''; b=a+'''\t\t\tif rgZN7Reordered2745 { reordered = append(reordered,int32(i)) }
''';assert part.count(a)==1;part=part.replace(a,b)
a='''\t}
\tms := g.zfam[v]''';b='''        if rgZN7Reordered2745 {
            // Test-only secondary group for nodes without ordered neighbours. Existing group never changes.
            // This is entirely resident layout metadata; stop optional work at 65536 tensor descriptors.
            schema := map[[32]byte][]int32{}
            budget := 65536
            for _, u := range reordered {
                nd, info := g.nodes[u], g.zn7Info(u)
                if len(info.lay.T)>budget {break};budget-=len(info.lay.T)
                ts:=slices.Clone(info.lay.T)
                slices.SortFunc(ts,func(a,b ncNumcoreTensor) int{return cmp.Compare(a.Name,b.Name)})
                h:=sha256.New();var word [8]byte
                writeInt:=func(n uint64){binary.LittleEndian.PutUint64(word[:],n);h.Write(word[:])}
                writeString:=func(v string){writeInt(uint64(len(v)));h.Write([]byte(v))}
                writeString(nd.obj.bucket)
                for _, t:=range ts {writeString(t.Name);writeInt(uint64(t.DT));writeInt(uint64(t.Len));writeInt(uint64(t.Cols))}
                var k [32]byte;h.Sum(k[:0]);schema[k]=append(schema[k],u)
            }
            for _, ms:=range schema {
                if len(ms)<2 {continue}
                slices.SortFunc(ms,func(a,b int32)int{return cmp.Or(g.nodes[a].obj.t.Compare(g.nodes[b].obj.t),cmp.Compare(a,b))})
                for _, u:=range ms {if len(g.zfam[u])==0 {g.zfam[u]=ms}}
            }
        }
\t}
\tms := g.zfam[v]''';assert part.count(a)==1;part=part.replace(a,b)
s=s[:start]+part+'\nvar rgZN7Reordered2745 bool // test-only experimental control\n\n'+s[end:]
p=Path(sys.argv[2]);p.mkdir(parents=True,exist_ok=True);o=p/'zeros3.go';o.write_text(s);subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(o)],check=True)
