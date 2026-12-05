from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
features=set(sys.argv[3].split(','))
def change(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a[:75])
 s=s.replace(a,b)
def scope_replace(start,end,fn):
 global s
 a=s.index(start)
 b=s.index(end,a+len(start))
 whole=s
 s=whole[a:b]
 fn()
 s=whole[:a]+s+whole[b:]

if 'table' in features:
 a=s.index('\t\ttype dj struct',s.index('func ncQcore_iq3Init'))
 b=s.index('\n\t})',a)
 s=s[:a]+'''		// The decoded grid coordinates are 2*lattice+1. Divide every
		// squared distance by four to get exact integer buckets 0..196.
		// Keep the first three distinct distances and original grid order
		// within each bucket; first-wins tie behavior is observable.
		const maxD=4*7*7
		for i:=0;i<4096;i++{
			if t.kmap[i]>=0 {continue}
			p0,p1,p2,p3:=i&7,(i>>3)&7,(i>>6)&7,(i>>9)&7
			var dist [512]uint8
			var count [maxD+1]uint16
			for j,g:=range ncQcore_kgrid512 {
				d0,d1,d2,d3:=int(g&7)-p0,int((g>>3)&7)-p1,int((g>>6)&7)-p2,int((g>>9)&7)-p3
				d:=d0*d0+d1*d1+d2*d2+d3*d3
				dist[j]=uint8(d)
				count[d]++
			}
			var selected [3]uint8
			var at [3]int
			ntotal,levels:=0,0
			for d,n:=range count{
				if n==0 {continue}
				selected[levels]=uint8(d)
				at[levels]=ntotal
				ntotal+=int(n)
				levels++
				if levels==3{break}
			}
			start:=len(t.neigh)
			t.kmap[i]=-int32(start+1)
			t.neigh=slices.Grow(t.neigh,1+ntotal)[:start+1+ntotal]
			t.neigh[start]=uint16(ntotal)
			bucket:=t.neigh[start+1:]
			for j,d:=range dist {
				for k:=0;k<levels;k++{
					if d==selected[k]{
						bucket[at[k]]=uint16(j);at[k]++;break
					}
				}
			}
		}'''+s[b:]

if 'half' in features:
 def half():
  change('''		e = 1
		for m&1024 == 0 {
			m <<= 1
			e--
		}''','''		shift := uint32(bits.LeadingZeros32(m)-21)
		e = 1-shift
		m <<= shift''')
 scope_replace('func ncQcoreF16to32','\nconst (',half)

if {'matrix','matrixcheck','matrixadaptive'} & features:
 def mat():
  change('''if !ok || n < 1 || n > ncQcore_maxIMEntries {''','''if !ok || n < 1 || n > ncQcore_maxIMEntries || n > (len(b)-p)/16 {''')
  if 'matrix' in features:
   change('''im := &ncQcoreIMatrix{W: make(map[string][]float32, n)}''','''// Each entry needs at least its three fields and one weight.
	// A conservative initial map also avoids reserving for duplicate names.
	im := &ncQcoreIMatrix{W: make(map[string][]float32, min(n,4096))}''')
  if 'matrixadaptive' in features:
   change('''im := &ncQcoreIMatrix{W: make(map[string][]float32, n)}
	for i := 0; i < n; i++ {''','''hint:=n
	if n>4096 {hint=64}
	im := &ncQcoreIMatrix{W: make(map[string][]float32, hint)}
	for i := 0; i < n; i++ {
		// Reserve large maps only once the observed names are mostly
		// distinct. Do not re-parse weights or reorder duplicate names.
		if hint<n && i>=64 && i&(i-1)==0 && 4*len(im.W)>=3*i {
			hint=n
			l2:=make(map[string][]float32,n)
			for k,v:=range im.W{l2[k]=v}
			im.W=l2
		}''')
 scope_replace('func ncQcoreParseIMatrix','// For returns',mat)

if 'matrixloop' in features:
 def loop():
  change('''		for j := range w {
			v := math.Float32frombits(binary.LittleEndian.Uint32(b[p+4*j:]))
			if ncall > 0 {
				v /= float32(ncall)
			}
			if v != v || v > math.MaxFloat32 || v < -math.MaxFloat32 {
				return nil, ncQcoreErrIMatrix
			}
			w[j] = v
		}''','''		src:=b[p:p+4*nval]
		if ncall>1 {
			calls:=float32(ncall)
			for j:=range w {
				u:=binary.LittleEndian.Uint32(src[4*j:])
				if u&0x7f800000==0x7f800000 {return nil,ncQcoreErrIMatrix}
				w[j]=math.Float32frombits(u)/calls
			}
		} else {
			for j:=range w {
				u:=binary.LittleEndian.Uint32(src[4*j:])
				if u&0x7f800000==0x7f800000 {return nil,ncQcoreErrIMatrix}
				w[j]=math.Float32frombits(u)
			}
		}''')
 scope_replace('func ncQcoreParseIMatrix','// For returns',loop)

if {'iq4','iq4lut','iq4gen'} & features:
 grid=[-127,-104,-83,-65,-49,-35,-22,-10,1,13,25,38,53,69,89,113]
 def tree(a,b,indent):
  if a==b: return indent+f'return {a}\n'
  c=(a+b+1)//2
  x=(grid[c]+grid[c-1])/2
  return indent+f"if x < {x:.1f} {{\n"+tree(a,c-1,indent+'\t')+indent+'}\n'+tree(c,b,indent)
 fn='// IQ4 has fixed, exactly representable midpoints. The right neighbor wins\n// midpoint ties, and all failed comparisons (NaN) reach the final index.\nfunc ncQcore_iq4Index(x float32) int {\n'+tree(0,15,'\t')+'}\n\n'
 if {'iq4lut','iq4gen'} & features:
  from bisect import bisect_right
  limits=[grid[i]+grid[i-1] for i in range(1,16)]
  lut=[bisect_right(limits,scaled) for scaled in range(-254,227)]
  fn='var ncQcore_iq4LUT = [...]uint8{\n'
  for i in range(0,len(lut),32): fn+='\t'+','.join(map(str,lut[i:i+32]))+',\n'
  fn+='}\n\n'
  if 'iq4gen' in features:
   fn='''// IQ4 midpoints are exact half-integers. Store the last bin reached
// at each floor(2*x), with ties assigned to the higher bin.
var ncQcore_iq4LUT=func()(bins [481]uint8){
 j:=0
 for i:=range bins {
  if j<15 && i-254>=int(ncQcore_kvaluesIQ4NL[j])+int(ncQcore_kvaluesIQ4NL[j+1]) {j++}
  bins[i]=uint8(j)
 }
 return
}()

'''
  fn+="""func ncQcore_iq4Index(x float32) int {
 if x<=-127 {return 0}
 if !(x<113) {return 15} // includes NaN as the arithmetic lookup does
 // Every acceptance midpoint is on an integer or half-integer.
 // Scale before conversion, and floor negatives without a biased add
 // in float32 that could round a just-below-midpoint value across it.
 y:=x*2
 n:=int(y)
 if y<float32(n){n--}
 return int(ncQcore_iq4LUT[n+254])
}

"""
 a=s.index('func ncQcore_rowIQ4')
 s=s[:a]+fn+s[a:]
 def use():
  global s
  assert s.count('ncQcore_bestIndexInt8(v, ')==4
  s=s.replace('ncQcore_bestIndexInt8(v, ','ncQcore_iq4Index(')
 scope_replace('func ncQcore_rowIQ4','func ncQcore_b2f',use)

if 'kweights' in features:
 def qx():
  change("""	var sumlx, suml2 float32
	for i := 0; i < n; i++ {""","""	var weights, products [32]float32
	wc,xc:=weights[:],products[:]
	if n>len(wc) {wc,xc=make([]float32,n),make([]float32,n)}
	var sumlx, suml2 float32
	for i := 0; i < n; i++ {""")
  change("""		w := wt(i)
		sumlx = ncQcore_madd(fm, ncQcore_mul(w, x[i]), ncQcore_b2f(l), sumlx)""","""		w := wt(i)
		wc[i],xc[i]=w,ncQcore_mul(w,x[i])
		sumlx = ncQcore_madd(fm, xc[i], ncQcore_b2f(l), sumlx)""")
  change("""			w := wt(i)
			sumlx += ncQcore_mul(ncQcore_mul(w, x[i]), ncQcore_b2f(l))""","""			w := wc[i]
			sumlx += ncQcore_mul(xc[i], ncQcore_b2f(l))""")
 scope_replace('func ncQcore_makeQxQuants','func ncQcore_makeQ3Quants',qx)
 def qthree():
  change("""	var sumlx, suml2 float32
	for i := 0; i < n; i++ {""","""	var weights, products [16]float32
	wc,xc:=weights[:],products[:]
	if n>len(wc) {wc,xc=make([]float32,n),make([]float32,n)}
	var sumlx, suml2 float32
	for i := 0; i < n; i++ {""")
  change("""		w := ncQcore_mul(x[i], x[i])
		sumlx += ncQcore_mul(ncQcore_mul(w, x[i]), ncQcore_b2f(l))""","""		w := ncQcore_mul(x[i], x[i])
		wc[i],xc[i]=w,ncQcore_mul(w,x[i])
		sumlx += ncQcore_mul(xc[i], ncQcore_b2f(l))""")
  change("""			w := ncQcore_mul(x[i], x[i])
			li := float32(L[i])
			slx := sumlx - ncQcore_mul(ncQcore_mul(w, x[i]), li)""","""			w := wc[i]
			li := float32(L[i])
			slx := sumlx - ncQcore_mul(xc[i], li)""")
  change("""slx += ncQcore_mul(ncQcore_mul(w, x[i]), ncQcore_b2f(nl))""","""slx += ncQcore_mul(xc[i], ncQcore_b2f(nl))""")
 scope_replace('func ncQcore_makeQ3Quants','func ncQcore_makeQkx2Quants',qthree)

if 'presize' in features:
 def coldreserve():
  change("""		const maxD =""","""		t.neigh = make([]uint16,0,32<<10)
		const maxD =""")
 # The source has not passed through gofmt yet.
 def rawcoldreserve():
  change("""		const maxD=4*7*7""","""		t.neigh=make([]uint16,0,32<<10)
		const maxD=4*7*7""")
 scope_replace('func ncQcore_iq3Init','const (',rawcoldreserve)

if 'iq3weighted' in features:
 def hoist():
  global s
  change("var weight, xval, waux [32]float32","var weight, xval, waux, wx [32]float32")
  change("""			var best float32
			scale := max / (2*kMaxQ - 1)""","""			for i:=0;i<bsz;i++ {wx[i]=ncQcore_mul(weight[i],xval[i])}
			var best float32
			scale := max / (2*kMaxQ - 1)""")
  needle='ncQcore_madd(fx&ncQcore_fx3Qx != 0, ncQcore_mul(w, xval[i]), q, sumqx)'
  assert s.count(needle)==2
  s=s.replace(needle,'ncQcore_madd(fx&ncQcore_fx3Qx != 0, wx[i], q, sumqx)')
 scope_replace('func ncQcore_rowIQ3S','// ncQcore_iq3FMA',hoist)

Path(sys.argv[2]).write_text(s)
