#!/usr/bin/env python3
"""Linked fast replay trial, applied to the independently verified MA82 source."""
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
def edit(s,k,v):
 assert s.count(k)==1,(s.count(k),k)
 return s.replace(k,v)
def region(mark,fn):
 global src
 i=src.index(mark); j=src.index("\n}\n",i)+3
 src=src[:i]+fn(src[i:j])+src[j:]
def fast(s):
 s=edit(s,'''func (l *hcLz4z3Linked) Next(content []byte, end int) (seqs []hcLz4z3Seq, ok bool) {''',
 '''func (l *hcLz4z3Linked) Next(content []byte, end int) ([]hcLz4z3Seq,bool) {
    return l.nextWindow(content,0,end)
}
// nextWindow keeps table entries and output decisions absolute even when old input bytes are gone.
func (l *hcLz4z3Linked) nextWindow(content []byte, origin,end int)(seqs []hcLz4z3Seq,ok bool){''')
 s=edit(s,"src := content[:end]","src := content[:end-origin]")
 s=s.replace("src[p:]","src[p-origin:]").replace("src[ip-1] == src[match-1]","src[ip-1-origin] == src[match-1-origin]")
 return edit(s,"hcLz4z3_count(src, ip+hcLz4z3_minMatch, match+hcLz4z3_minMatch, matchlimit)",
   "hcLz4z3_count(src, ip-origin+hcLz4z3_minMatch, match-origin+hcLz4z3_minMatch, matchlimit-origin)")
region("func (l *hcLz4z3Linked) Next(",fast)
preview=r'''
// The preview skips only recipe bytes. Full replay still performs all original
// parsing and validations; mixed/higher-compression profiles use the old path.
func hcLz4z3_fastWindowProfile(r hcLz4z3_rd, nb uint64, d hcLz4z3_descriptor, lim hcLz4z3Limits)(id,acc,last int,ok bool){
 last=-1
 for i:=uint64(0);i<nb;i++{
  tag,e:=r.take(1);if e!=nil||tag[0]>3||tag[0]&2!=0&&!d.bcks{return 0,0,-1,false}
  if _,e=r.uv(uint64(d.bmax));e!=nil{return 0,0,-1,false}
  if tag[0]&1==0{
   k,e:=r.take(1);if e!=nil{return 0,0,-1,false}
   switch k[0]{
   case hcLz4z3KindExplicit:
   case hcLz4z3KindPredicted,hcLz4z3KindHybrid:
    b,e:=r.take(1);if e!=nil{return 0,0,-1,false}
    pred:=int(b[0])
    if pred!=hcLz4z3PredLinkPrefix&&pred!=hcLz4z3PredLinkExt{return 0,0,-1,false}
    a,e:=r.uv(65537);if e!=nil||a<1{return 0,0,-1,false}
    if id!=0&&(id!=pred||acc!=int(a)){return 0,0,-1,false}
    id,acc,last=pred,int(a),int(i)
    if k[0]==hcLz4z3KindHybrid{
     if _,e=r.uv(uint64(lim.MaxSeqs));e!=nil{return 0,0,-1,false}
    }
   default:return 0,0,-1,false
   }
   if k[0]!=hcLz4z3KindPredicted{
    n,e:=r.uv(uint64(lim.MaxSeqs));if e!=nil||n>uint64(len(r.b)-r.i){return 0,0,-1,false}
    for j:=uint64(0);j<n;j++{
     if _,e=r.uv(uint64(lim.MaxDecoded));e!=nil{return 0,0,-1,false}
     if j+1<n{
      if _,e=r.uv(uint64(lim.MaxDecoded));e!=nil{return 0,0,-1,false}
      if v,e:=r.uv(hcLz4z3_maxOff);e!=nil||v<1{return 0,0,-1,false}
     }
    }
   }
  }
  if tag[0]&2!=0{if _,e=r.take(4);e!=nil{return 0,0,-1,false}}
 }
 return id,acc,last,true
}
'''
def replay(s):
 s=edit(s,"\tframeHash := hcLz4z3_newDigest32(0)","\tframeHash := hcLz4z3_newDigest32(0)\n"+
 '''    var window []byte
	var fast *hcLz4z3Linked
	lastFast:=-1
	sliding:=false
	if !d.indep {
		var id,acc int
		id,acc,lastFast,sliding=hcLz4z3_fastWindowProfile(*r,nb,d,lim)
		if sliding && id!=0 {fast=&hcLz4z3Linked{Ext:id==hcLz4z3PredLinkExt,Accel:acc}}
	}''')
 s=edit(s,'''		start := len(content)
		frameN += int64(n)
		if !d.indep {
			content = append(content, p...)
			lr.ends = append(lr.ends, len(content))
		} else if d.ccks {
			frameHash.write(p)
		}''',
 '''		start := len(content)
		var fastSeq []hcLz4z3Seq
		var fastOK bool
		var historyN int
		if sliding {
			historyN=len(window)
			origin:=int(frameN)-historyN
			window=append(window,p...)
			if fast!=nil&&int(i)<=lastFast {fastSeq,fastOK=fast.nextWindow(window,origin,int(frameN)+len(p))}
		}
		frameN += int64(n)
		if !d.indep && !sliding {
			content=append(content,p...)
			lr.ends=append(lr.ends,len(content))
		}else if d.ccks {frameHash.write(p)}''')
 s=edit(s,'''			if !d.indep {
				hist = content[max(0, start-hcLz4z3_maxOff):start]
			}''','''			if sliding {
				hist=window[:historyN]
			} else if !d.indep {
				hist=content[max(0,start-hcLz4z3_maxOff):start]
			}''')
 s=edit(s,'''				if sq, err = lr.seqs(content, int(i), rc); err != nil {
					return err
				}''','''				if sliding {
					if !fastOK{return hcLz4z3_recipeErr("linked predictor overflows the block budget")}
					sq=fastSeq
					if rc.Kind==hcLz4z3KindHybrid{
						if rc.Prefix>len(sq){return hcLz4z3_recipeErr("prefix %d beyond %d predicted sequences",rc.Prefix,len(sq))}
						sq=append(append([]hcLz4z3Seq(nil),sq[:rc.Prefix]...),rc.Seqs...)
					}
				} else if sq,err=lr.seqs(content,int(i),rc);err!=nil{return err}''')
 s=edit(s,"\t\t*total += int64(n)","\t\tif sliding {nKeep:=min(len(window),1<<16);copy(window,window[len(window)-nKeep:]);window=window[:nKeep]}\n\t\t*total += int64(n)")
 s=edit(s,'''\t\tif d.indep {
			c = frameHash.sum()''','''		if d.indep || sliding {
			c = frameHash.sum()''')
 return preview+s
region("func hcLz4z3_replayFrame(",replay)
if len(sys.argv)>3 and "tuned" in sys.argv[3]:
 # Strip logical-origin arithmetic from ordinary analysis/replay without two parsers.
 anchor="func (l *hcLz4z3Linked) nextWindow(content []byte, origin,end int)(seqs []hcLz4z3Seq,ok bool){"
 src=edit(src,"return l.nextWindow(content,0,end)","return hcLz4z3_linkFastNext[[0]byte](l,content,0,end)")
 src=edit(src,anchor,'''func (l *hcLz4z3Linked) nextWindow(content []byte, origin,end int)([]hcLz4z3Seq,bool){
 return hcLz4z3_linkFastNext[[1]byte](l,content,origin,end)
}
type hcLz4z3_linkReadMode interface { ~[0]byte | ~[1]byte }
func hcLz4z3_linkFastNext[M hcLz4z3_linkReadMode](l *hcLz4z3Linked, content []byte,origin,end int)(seqs []hcLz4z3Seq,ok bool){
 var mode M
 if len(mode)==0 {origin=0}
''')
 def tune(s):
  s=edit(s,"    var window []byte","    var window,storage []byte")
  before='''		if uint64(cap(blockBuf)) < n {
			blockBuf = make([]byte, n)
		}
		p := blockBuf[:n]'''
  after='''		var p []byte
		historyN:=0
		if sliding {
			historyN=len(window)
			if cap(window)-historyN<int(n) {
				if cap(storage)<historyN+int(n) {
					storage=make([]byte,historyN+2*int(n))
				}
				copy(storage,window)
				window=storage[:historyN]
			}
			window=window[:historyN+int(n)]
			p=window[historyN:]
		}else{
			if uint64(cap(blockBuf))<n{blockBuf=make([]byte,n)}
			p=blockBuf[:n]
		}'''
  s=edit(s,before,after)
  s=edit(s,"\t\tvar historyN int\n","")
  s=edit(s,"\t\t\thistoryN=len(window)\n\t\t\torigin:=","\t\t\torigin:=")
  s=edit(s,"\t\t\twindow=append(window,p...)\n","")
  s=edit(s,"copy(window,window[len(window)-nKeep:]);window=window[:nKeep]","window=window[len(window)-nKeep:]")
  return s
 region("func hcLz4z3_replayFrame(",tune)
if len(sys.argv)>3 and "gated" in sys.argv[3]:
 def gate(s):
  s=edit(s,"last=-1","last=-1\n var total uint64")
  s=edit(s,"if _,e=r.uv(uint64(d.bmax));e!=nil{return 0,0,-1,false}",
    "nPayload,e:=r.uv(uint64(d.bmax));if e!=nil{return 0,0,-1,false};total+=nPayload")
  return edit(s,"return id,acc,last,true","return id,acc,last,nb!=0&&total>=1<<20&&total/nb>=1<<15")
 region("func hcLz4z3_fastWindowProfile(",gate)
 def gateReplay(s):
  return edit(s,"if !d.indep {\n        var id,acc int".replace("        ","\t\t"),
   "if !d.indep && nb!=0 && (!d.csize || (binary.LittleEndian.Uint64(hdr[6:])>=1<<20&&binary.LittleEndian.Uint64(hdr[6:])/nb>=1<<15)) {\n\t\tvar id,acc int")
 region("func hcLz4z3_replayFrame(",gateReplay)
Path(sys.argv[2]).write_text(src)
