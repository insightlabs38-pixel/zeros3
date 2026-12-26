from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) snapCompareCursors(')
b=s.index('// ftDiffKeys',a)
f=s[a:b]
x='''	chunks := func(r snapRow) ([]bundleChunkDesc, string, error) {
		man, e := s.readVerifiedManifestH'''
y='''	// Sample a short periodic prefix of the changed manifest stream.
	// Do not allocate or maintain the larger memo on a distinct workload.
	type identity struct {man [16]byte; sha [32]byte; seen bool}
	type memoSlot struct {
		identity
		ready bool
		rows []bundleChunkDesc
		body string
		charge int
	}
	var sample [32]identity
	var memo *[256]memoSlot
	var position uint32
	used:=0
	const memoBudget=4<<20
	chunks := func(r snapRow) ([]bundleChunkDesc, string, error) {
		var m *memoSlot
		same:=false
		if memo==nil {
			at:=position&255
			position++
			if at<32 {
				if at==0 {clear(sample[:])}
				p:=&sample[r.sha[0]&31]
				if p.seen&&p.man==r.man&&p.sha==r.sha {
					memo=new([256]memoSlot)
				} else { *p=identity{r.man,r.sha,true} }
			}
		}
		if memo!=nil {
			m=&memo[r.sha[0]]
			same=m.seen&&m.man==r.man&&m.sha==r.sha
			if same&&m.ready {return m.rows,m.body,nil}
			if !same {
				used-=m.charge
				*m=memoSlot{identity:identity{r.man,r.sha,true}}
			}
		}
		man, e := s.readVerifiedManifestH'''
assert f.count(x)==1;f=f.replace(x,y)
x='''		return out, man.ObjectSHA256, nil
	}
	have := map[[32]byte]bool{}'''
y='''		if same {
			charge:=64+len(man.ObjectSHA256)+cap(out)*40
			if charge<=memoBudget-used {
				m.rows,m.body,m.charge,m.ready=out,man.ObjectSHA256,charge,true
				used+=charge
			}
		}
		return out, man.ObjectSHA256, nil
	}
	have := map[[32]byte]bool{}'''
assert f.count(x)==1;f=f.replace(x,y)
Path(sys.argv[2]).write_text(s[:a]+f+s[b:])
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
