from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func lzrcDecode(win');z=s.index('// rcLit decodes',a);body=s[a:z]
over='''default:
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}'''
assert body.count(over)==1
def variant(name,new):
 return body.replace('func lzrcDecode(', 'func '+name+'(').replace(over,new)
fast='''case dist > 0 && n >= NT:
            ma2355Overlap(win[pos:pos+int(n)],win[pos-dist:pos])
        '''+over
census='''default:
            ma2355Count[0]++
            ma2355Count[1]+=uint64(n)
            if n>=16 && dist>0 {
                ma2355Count[2]++
                ma2355Count[3]+=uint64(n)
                if n>=32 { ma2355Count[4]++;ma2355Count[5]+=uint64(n) }
                if dist==1 { ma2355Count[6]++;ma2355Count[7]+=uint64(n) }
            }
			for i := range int(n) {
				win[pos+i] = win[pos-dist+i]
			}
		}'''
bf=r'''
var ma2355Count [8]uint64 // single-threaded census variant only

func ma2355Overlap(dst, prev []byte) {
 written:=copy(dst,prev)
 for written<len(dst){
  written+=copy(dst[written:],dst[:written])
 }
}

func ma2355OverlapWord(dst, prev []byte) {
 if len(prev)!=1 {
  ma2355Overlap(dst, prev)
  return
 }
 u:=uint64(prev[0])*0x0101010101010101
 for len(dst)>=8 {
  binary.LittleEndian.PutUint64(dst,u)
  dst=dst[8:]
 }
 for i:=range dst {dst[i]=prev[0]}
}
'''
p.write_text(s[:z]+bf+variant('ma2355Census',census)+variant('ma2355Doubling16',fast.replace('NT','16'))+variant('ma2355Doubling32',fast.replace('NT','32'))+variant('ma2355Word16',fast.replace('NT','16').replace('ma2355Overlap(','ma2355OverlapWord('))+s[z:])
