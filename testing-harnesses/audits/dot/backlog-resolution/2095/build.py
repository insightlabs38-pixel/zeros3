from pathlib import Path
import subprocess,tempfile
d=Path(__file__).parent;p=Path('/tmp/zs-base219/zeros3.go');a=p.read_text();s=a
start=a.index('func (s *Store) arrayCheck(tree string');end=a.index('// arrayWalkHost',start)
oracle=a[start:end].replace('func (s *Store) arrayCheck(', 'func (s *Store) arrayCheck2095Stock(',1).replace('checkUnits(', 'checkUnits2095Stock(')
(d/'stock_oracle_test.go').write_text('package main\nimport("cmp";"crypto/sha256";"encoding/hex";"fmt";"slices")\n'+oracle)
def r(x,y):
 global s
 assert s.count(x)==1,(s.count(x),x[:160]);s=s.replace(x,y,1)
old='''		it.Files = len(cells)
		for _, c := range cells {
			if !units {
				break
			}
			src, err := f.open(a.fileOf(c))
			if err == nil && src != nil {
				var st arrayReadStats
				out := make([]byte, 0)
				whole := arraySel{make([]int64, len(c)), make([]int64, len(c)), make([]int64, len(c))} // meets nothing
				err = a.checkUnits(src, a.chain, a.chunk, arrayOrigin(c, a.chunk), whole, out, &st)
				it.Units += st.Chunks
			}
			if err != nil {
				res.Damaged++
				if len(it.Problems) < 20 {
					it.Problems = append(it.Problems, fmt.Sprintf("%s: %v", a.fileOf(c), err))
				}
			}
		}'''
new='''		it.Files = len(cells)
		checkCell := func(c []int64, sel arraySel, out []byte) {
			src, err := f.open(a.fileOf(c))
			if err == nil && src != nil {
				var st arrayReadStats
				err = a.checkUnits(src, a.chain, a.chunk, arrayOrigin(c, a.chunk), sel, out, &st)
				it.Units += st.Chunks
			}
			if err != nil {
				res.Damaged++
				if len(it.Problems) < 20 {
					it.Problems = append(it.Problems, fmt.Sprintf("%s: %v", a.fileOf(c), err))
				}
			}
		}
		// The full checker must visit every stored unit, not just units
		// that intersect the logical shape. When a bounded C-order slab
		// fits, copy its logical intersection directly from that proof.
		// Larger or empty geometries keep the established two-pass path.
		first := slices.Clone(a.shape)
		if len(first) != 0 { first[0] = min(first[0], a.chunk[0]) }
		if units && digest && !slices.Contains(a.shape, 0) && arrayProd(first)*int64(a.dtype.size) <= arrayDecodedBudget {
			h := sha256.New()
			at := 0
			slab := func(sel arraySel, row int64) {
				var out []byte
				if len(it.Problems) == 0 { out = arrayFillOf(a.fill, arrayProd(sel.count)) }
				for at < len(cells) && (len(a.shape)==0 || cells[at][0] == row) {
					checkCell(cells[at], sel, out); at++
				}
				if len(it.Problems)==0 { h.Write(out) }
			}
			if len(a.shape)==0 {
				slab(arraySel{},0)
			} else {
				rows:=max(a.chunk[0],1)
				for lo:=int64(0);lo<a.shape[0];lo+=rows {
					box:=arrayBox{make([]int64,len(a.shape)),slices.Clone(a.shape)}
					box.lo[0],box.hi[0]=lo,min(lo+rows,a.shape[0])
					slab(box.sel(),lo/rows)
				}
			}
			if at != len(cells) { return fmt.Errorf("%w: stored array cell outside checked slabs",errArrayDamaged) }
			if len(it.Problems)==0 { it.Digest=hex.EncodeToString(h.Sum(nil)) }
			return nil
		}
		for _, c := range cells {
			if !units { break }
			whole := arraySel{make([]int64,len(c)),make([]int64,len(c)),make([]int64,len(c))}
			checkCell(c,whole,nil)
		}'''
r(old,new)
r('''		st.Chunks++
		_, err = chain.decode(raw, cs, a.dtype)
		return err
	}
	sh := chain.ab.shard''','''		st.Chunks++
		elems, err := chain.decode(raw, cs, a.dtype)
		if err != nil { return err }
		if len(out)!=0 {
			k0,n,at,step,ok:=arrayPart(s,origin,cs,a.shape)
			if ok { arrayCopy(out,s.count,k0,slices.Repeat([]int64{1},len(cs)),elems,cs,at,step,n,a.dtype.size) }
		}
		return nil
	}
	sh := chain.ab.shard''')
with tempfile.TemporaryDirectory() as td:
 q=Path(td)/'zeros3.go';q.write_text(s);subprocess.run(['gofmt','-w',str(q)],check=True)
 a=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',str(p),str(q)],capture_output=True)
 assert a.returncode==1;(d/'native.patch').write_bytes(a.stdout)
subprocess.run(['gofmt','-w',str(d/'stock_oracle_test.go')],check=True)
