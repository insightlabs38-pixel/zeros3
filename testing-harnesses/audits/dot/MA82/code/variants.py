#!/usr/bin/env python3
from pathlib import Path
import sys
source=Path(sys.argv[1]).read_text()
modes=set(sys.argv[3].split(",")) if len(sys.argv)>3 else set()
def edit(text,k,v):
 assert text.count(k)==1,(text.count(k),k)
 return text.replace(k,v)
def region(name, fn):
 global source
 i=source.index("func "+name+"(")
 j=source.index("\n}\n",i)+3
 source=source[:i]+fn(source[i:j])+source[j:]
if "decode" in modes:
 def decode(s):
  s=edit(s,"out := make([]byte, nh, nh+max(want, 0))\n\tcopy(out, hist)","out := make([]byte, 0, max(want, 0))")
  s=s.replace("len(out)-nh","len(out)").replace("len(out) - nh","len(out)")
  s=edit(s,'if off == 0 || off > len(out) {\n\t\t\treturn nil, nil, hcLz4z3_corrupt("offset %d with %d bytes of history", off, len(out))',
    'if off == 0 || off > nh+len(out) {\n\t\t\treturn nil, nil, hcLz4z3_corrupt("offset %d with %d bytes of history", off, nh+len(out))')
  old='''		if off >= ml {
			out = append(out, out[len(out)-off:len(out)-off+ml]...)
		} else {
			for i := 0; i < ml; i++ { // overlapping copy repeats the last 'off' bytes
				out = append(out, out[len(out)-off])
			}
		}
'''
  new='''		remaining := ml
		if from:=len(out)-off; from < 0 {
			// Only fetch the old history bytes actually named by the match.
			part:=min(remaining,-from)
			out=append(out,hist[nh+from:nh+from+part]...)
			remaining-=part
		}
		if remaining>0 {
			if off >= remaining {
				out=append(out,out[len(out)-off:len(out)-off+remaining]...)
			} else if remaining <= 32 {
				for i:=0;i<remaining;i++ { out=append(out,out[len(out)-off]) }
			} else {
				at:=len(out)
				out=slices.Grow(out,remaining)[:at+remaining]
				wrote:=copy(out[at:],out[at-off:at])
				for wrote<remaining{wrote+=copy(out[at+wrote:],out[at:at+wrote])}
			}
		}
'''
  s=edit(s,old,new)
  return edit(s,"return out[nh:], seqs, nil","return out, seqs, nil")
 region("hcLz4z3DecodeH",decode)
if "hint" in modes:
 assert "decode" in modes
 def addHint(s):
  return edit(s,"out := make([]byte, 0, max(want, 0))",'''initial := max(want,0)
	if want<0 && nh>0 {
		// The previous block is a bounded allocation hint, not copied history.
		initial=min(nh,lim.MaxDecoded)
	}
	out := make([]byte,0,initial)''')
 region("hcLz4z3DecodeH",addHint)
if "build" in modes:
 def build(s):
  i=s.index("\t\t\tif pos >= s.Off && s.Off >= s.Match {")
  j=s.index("\n\t\t\tout = append(out, byte(s.Off)",i)
  return s[:i]+'''			from:=pos-s.Off
			n:=s.Match
			dst:=plain[pos:pos+n]
			if from<0 {
				part:=min(n,-from)
				if !bytes.Equal(dst[:part],hist[nh+from:nh+from+part]) {
					return nil,hcLz4z3_recipeErr("sequence %d: payload differs from the match source",i)
				}
				dst=dst[part:]
				from+=part
			}
			// The complete decoded block is already present. Comparing overlapping
			// slices checks exactly the same source bytes as the scalar forward walk.
			if len(dst)>0 && !bytes.Equal(dst,plain[from:from+len(dst)]) {
				return nil,hcLz4z3_recipeErr("sequence %d: payload differs from the match source",i)
			}
'''.rstrip("\n")+s[j:]
 region("hcLz4z3BuildH",build)
if "analyze" in modes:
 def analyze(s):
  s=edit(s,"var content []byte // this frame's payload so far","frameStart := pb.Len()")
  s=edit(s,"\t\tvar payload []byte","\t\tcontent := pb.Bytes()[frameStart:]\n\t\tvar payload []byte")
  s=edit(s,"\t\tcontent = append(content, payload...)\n","\t\tpb.Write(payload)\n")
  s=edit(s,"la.block(content, len(payload), lseqs, tag, ext)","la.block(pb.Bytes()[frameStart:], len(payload), lseqs, tag, ext)")
  s=edit(s,"\t\tpb.Write(payload)\n\t}\n","\t}\n\tcontent:=pb.Bytes()[frameStart:]\n")
  return s
 region("hcLz4z3_analyzeFrame",analyze)
if "buffer" in modes or "checksum" in modes:
 def replay(s):
  if "buffer" in modes:
   s=edit(s,"\tvar content []byte","\tvar content []byte\n\tvar blockBuf []byte")
   s=edit(s,"\t\tp := make([]byte, n)","\t\tif uint64(cap(blockBuf))<n {blockBuf=make([]byte,n)}\n\t\tp:=blockBuf[:n]")
  if "checksum" in modes:
   s=edit(s,"\tvar lr hcLz4z3_linkRun","\tvar lr hcLz4z3_linkRun\n\tvar frameN int64\n\tframeHash:=hcLz4z3_newDigest32(0)")
   s=edit(s,"if int64(len(content))+int64(n) > int64(lim.MaxDecoded)","if frameN+int64(n) > int64(lim.MaxDecoded)")
   s=edit(s,"\t\tcontent = append(content, p...)\n\t\tlr.ends = append(lr.ends, len(content))",
     "\t\tframeN+=int64(n)\n\t\tif !d.indep {content=append(content,p...);lr.ends=append(lr.ends,len(content))}else if d.ccks {frameHash.write(p)}")
   s=edit(s,"c = hcLz4z3XXH32(content, 0)","if d.indep { c=frameHash.sum() }else{c=hcLz4z3XXH32(content,0)}")
  return s
 region("hcLz4z3_replayFrame",replay)
if "checksum" in modes:
 digest=r'''
// digest32 streams the existing XXH32 frame-content checksum without retaining the frame.
type hcLz4z3_digest32 struct {
 seed uint32
 lane [4]uint32
 n uint64
 used int
 tail [16]byte
}
func hcLz4z3_newDigest32(seed uint32) hcLz4z3_digest32 {
 return hcLz4z3_digest32{seed:seed,lane:[4]uint32{seed+hcLz4z3_p32a+hcLz4z3_p32b,seed+hcLz4z3_p32b,seed,seed-hcLz4z3_p32a}}
}
func (d *hcLz4z3_digest32) step(p []byte) {
 for j:=range d.lane {
  d.lane[j]=bits.RotateLeft32(d.lane[j]+binary.LittleEndian.Uint32(p[j*4:])*hcLz4z3_p32b,13)*hcLz4z3_p32a
 }
}
func (d *hcLz4z3_digest32) write(p []byte) {
 d.n+=uint64(len(p))
 if d.used!=0{
  n:=copy(d.tail[d.used:],p)
  d.used+=n;p=p[n:]
  if d.used<16{return}
  d.step(d.tail[:]); d.used=0
 }
 for len(p)>=16{d.step(p[:16]);p=p[16:]}
 d.used=copy(d.tail[:],p)
}
func (d *hcLz4z3_digest32) sum() uint32 {
 h:=d.seed+hcLz4z3_p32e
 if d.n>=16{h=bits.RotateLeft32(d.lane[0],1)+bits.RotateLeft32(d.lane[1],7)+bits.RotateLeft32(d.lane[2],12)+bits.RotateLeft32(d.lane[3],18)}
 h+=uint32(d.n)
 p:=d.tail[:d.used]
 for len(p)>=4{h=bits.RotateLeft32(h+binary.LittleEndian.Uint32(p)*hcLz4z3_p32c,17)*hcLz4z3_p32d;p=p[4:]}
 for _,b:=range p{h=bits.RotateLeft32(h+uint32(b)*hcLz4z3_p32e,11)*hcLz4z3_p32a}
 h^=h>>15;h*=hcLz4z3_p32b;h^=h>>13;h*=hcLz4z3_p32c;h^=h>>16
 return h
}
'''
 source=edit(source,"func hcLz4z3_replayFrame(",digest+"\nfunc hcLz4z3_replayFrame(")
Path(sys.argv[2]).write_text(source)
