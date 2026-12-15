from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (e *pdEncoder) write(');j=s.index('\nfunc ',i+1)
v=s[i:j]
q='\te.bw.reset(dst)\n\tif useFixed {'
assert v.count(q)==1
v=v.replace(q,'''    e.bw.reset(dst)
    ll,dl,lc,dc:=&e.ll,&e.dl,&e.lc,&e.dc
	if useFixed {''')
a=v.index('\t\tvar fc [288]uint16')
z=v.index('\n\t} else {',a)
legacy=v[a:z]
v=v[:a]+'''        switch ma3340Arm.Load(){
        case 1:
            e.ll,e.dl,e.lc,e.dc=ma3340FixedLL,ma3340FixedDL,ma3340FixedLC,ma3340FixedDC
        case 2:
            ll,dl,lc,dc=&ma3340FixedLL,&ma3340FixedDL,&ma3340FixedLC,&ma3340FixedDC
        default:
'''+legacy+'''
        }'''+v[z:]
a=v.index('\n\tfor _, t := range e.toks {',v.index('e.bw.reset(dst)'))
v=v[:a]+v[a:].replace('e.lc[','lc[').replace('e.dc[','dc[').replace('e.ll[','ll[').replace('e.dl[','dl[')
s=s[:i]+v+s[j:]
s+='''
var ma3340Arm atomic.Int32
var ma3340FixedLL = [286]uint8(pdFixedLL[:286])
var ma3340FixedDL = func()(out [30]uint8){for i:=range out{out[i]=5};return}()
var ma3340FixedLC = func()(out [286]uint16){var c [288]uint16;pdCanon(pdFixedLL[:],c[:]);copy(out[:],c[:286]);return}()
var ma3340FixedDC = func()(out [30]uint16){pdCanon(ma3340FixedDL[:],out[:]);return}()
'''
b.write_text(s)
