import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text()
anchor=''' t:=le.Uint64(h[:]);if t<uint64(q.PointOffset+8)||t>uint64(q.PointEnd-8){return fail("invalid or unsupported pointer")}
 table:=int64(t);size:=q.PointEnd-table'''
replace=''' t:=le.Uint64(h[:]);tableEnd:=q.PointEnd
 if t==^uint64(0){
  // A non-seekable producer places the actual table pointer at exact
  // EOF. Separate declared EVLR extents from the trailing pointer.
  if v.size<8{return fail("missing EOF table pointer")}
  tail:=v.size-8
  if len(q.EVLRs)>0{
   if q.EVLRend!=tail{return fail("EOF pointer or EVLR extent")}
  }else{
   if q.PointEnd!=v.size||q.Waveform!=0||tail<q.PointOffset+8{return fail("EOF pointer extent")}
   tableEnd=tail
  }
  if e:=lasPhysicalRead(v.source,h[:],tail);e!=nil{return nil,e};t=le.Uint64(h[:])
 }
 if tableEnd<q.PointOffset+16||t<uint64(q.PointOffset+8)||t>uint64(tableEnd-8){return fail("invalid or unsupported pointer")}
 table:=int64(t);size:=tableEnd-table'''
assert old.count(anchor)==1;s=old.replace(anchor,replace)
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
