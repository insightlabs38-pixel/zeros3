import pathlib,sys,difflib,subprocess,os,re
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text();o=s
def one(a,b):
 global o
 assert o.count(a)==1,(a[:120],o.count(a));o=o.replace(a,b,1)
# Exact qualified signed integer layout reference. Distinct wire flag and
# feature, independent from the previous ByteArray candidate.
core=(d.parent/'1925/int_layout_test.go').read_text()
helpers=core[core.index('type intHeader1925 struct'):].replace('intHeader1925','repPQIntHeader').replace('maskInt1925','repPQIntMask').replace('intHeaderRead1925','repPQIntReadHeader').replace('appendField1925','repPQIntAppendField').replace('takeField1925','repPQIntTakeField').replace('readBits1925','repPQIntReadBits').replace('writeBits1925','repPQIntWriteBits').replace('appendWord1925','repPQIntAppendWord').replace('word1925','repPQIntWord').replace('decodeIntRef1925','repPQIntDecode').replace('minInt1925','min').replace('encodeIntRef1925','repPQIntEncode')
# Remove renamed small min helper (stdlib min).
a=helpers.index('func min(a, b int)');z=helpers.index('func repPQIntEncode',a);helpers=helpers[:a]+helpers[z:]
a=helpers.index('func repPQIntReadBits');z=helpers.index('func repPQIntAppendWord',a)
helpers=helpers[:a]+"""func repPQIntReadBits(b []byte, pos, width int) uint64 {
 var result uint64
 for shift:=0; width>0; {
  bit:=pos&7
  n:=min(width,8-bit)
  result|=uint64((b[pos/8]>>bit)&byte((1<<n)-1))<<shift
  pos+=n; shift+=n; width-=n
 }
 return result
}
func repPQIntWriteBits(b []byte,pos,width int,v uint64) bool {
 if width<64 && v>>width!=0 { return false }
 for width>0 {
  bit:=pos&7;n:=min(width,8-bit)
  b[pos/8]|=byte(v&((1<<n)-1))<<bit
  pos+=n; width-=n; v>>=n
 }
 return true
}
"""+helpers[z:]
helpers+="""
// Logical fixed-width integer records. Preserve exact original block headers,
// used widths and arbitrary final miniblock padding in the layout stream.
func repPQdecodeDeltaInt(b []byte,count,width int,lim repPQLimits)(repPQrecs,[]byte,error){
 var r repPQrecs
 h,e:=repPQIntReadHeader(b,width)
 if e!=nil || count!=h.count { return r,nil,fmt.Errorf("parquet delta integer count") }
 canon,layout,e:=repPQIntDecode(b,width,lim.MaxPage)
 if e!=nil { return r,nil,e }
 if int64(len(layout))>lim.MaxPage {return r,nil,fmt.Errorf("parquet delta integer layout size")}
 return repPQrecs{fixed:width,buf:canon,n:count},layout,nil
}
func repPQencodeDeltaInt(r *repPQrecs,layout []byte)([]byte,bool){
 b,e:=repPQIntEncode(r.buf,layout,r.fixed);return b,e==nil
}
"""
anchor='// Port source: zeros3-z3/parquetz3/page.go\n// layout is the page-layout recipe'
one(anchor,helpers+'\n'+anchor)
one('case repPQEncDeltaLenBA:\n\t\treturn c.Phys == repPQTByteArr','case repPQEncDeltaBin:\n\t\treturn c.Phys==repPQTInt32 || c.Phys==repPQTInt64\n\tcase repPQEncDeltaLenBA:\n\t\treturn c.Phys == repPQTByteArr')
one('case pg.Enc == repPQEncDeltaLenBA:\n\t\treturn repPQencodeDeltaLength(&pc.vals, lay.Delta)','case pg.Enc==repPQEncDeltaBin && (c.Phys==repPQTInt32||c.Phys==repPQTInt64):\n\t\treturn repPQencodeDeltaInt(&pc.vals, lay.Delta)\n\tcase pg.Enc == repPQEncDeltaLenBA:\n\t\treturn repPQencodeDeltaLength(&pc.vals, lay.Delta)')
one('case pg.Enc == repPQEncDeltaLenBA:\n\t\tpc.vals, lay.Delta, err = repPQdecodeDeltaLength(values, pc.present, lim)','case pg.Enc==repPQEncDeltaBin && (c.Phys==repPQTInt32||c.Phys==repPQTInt64):\n\t\tpc.vals,lay.Delta,err=repPQdecodeDeltaInt(values,pc.present,c.width(),lim)\n\t\tif err!=nil{return pc,lay,err}\n\tcase pg.Enc == repPQEncDeltaLenBA:\n\t\tpc.vals, lay.Delta, err = repPQdecodeDeltaLength(values, pc.present, lim)')
# New orthogonal version flag, old base and previous flags have unchanged bytes.
one('repPQrecipeNest = 0x20\n)', 'repPQrecipeNest = 0x20\n\t// Logical DELTA_BINARY_PACKED values carry both exact length streams.\n\trepPQrecipeDeltaInt = 0x80\n)')
one('return v &^ (repPQrecipeFrag | repPQrecipeNest)', 'return v &^ (repPQrecipeFrag | repPQrecipeNest | repPQrecipeDeltaInt)')
one('Stream       bool // the compression member is a streaming-Brotli recipe: the recipe is version 3 (set by the encoder only)', 'Stream       bool // the compression member is a streaming-Brotli recipe: the recipe is version 3 (set by the encoder only)\n\tDeltaInt      bool // logical DELTA_BINARY_PACKED page, also retained when the writer drops Page')
one('s.Page, s.Kind = &pi.Page, repPQSegData\n\t\t\tif pi.Mode == repPQModeDict', 's.Page, s.Kind = &pi.Page, repPQSegData\n\t\t\ts.DeltaInt = pi.Page.Enc == repPQEncDeltaBin\n\t\t\tif pi.Mode == repPQModeDict')
one('nest := r.nested()\n\tif nest {\n\t\tver |= repPQrecipeNest\n\t}\n\tb := []byte{ver}', 'nest := r.nested()\n\tif nest {\n\t\tver |= repPQrecipeNest\n\t}\n\tfor i := range r.Segs {\n\t\ts := &r.Segs[i]\n\t\tif s.Kind == repPQSegData && (s.DeltaInt || s.Page != nil && s.Page.Enc == repPQEncDeltaBin) {\n\t\t\tver |= repPQrecipeDeltaInt\n\t\t\tbreak\n\t\t}\n\t}\n\tb := []byte{ver}')
one('sawHard, sawFrag := false, false\n\tout := &repPQRecipe', 'sawHard, sawFrag, sawDeltaInt := false, false, false\n\tdeltaInt := ver&repPQrecipeDeltaInt != 0\n\tout := &repPQRecipe')
one('if s.Page.Enc == repPQEncDeltaLenBA {\n\t\t\t\ts.Lay.Delta = r.take(r.uv(uint64(lim.MaxPage)))\n\t\t\t}', 'if s.Page.Enc == repPQEncDeltaBin {\n\t\t\t\tif !deltaInt || (col.Phys != repPQTInt32 && col.Phys != repPQTInt64) {\n\t\t\t\t\tr.fail("segment %d: delta integer encoding without valid feature", i)\n\t\t\t\t}\n\t\t\t\tsawDeltaInt, s.DeltaInt = true, true\n\t\t\t}\n\t\t\tif s.Page.Enc == repPQEncDeltaLenBA || s.DeltaInt {\n\t\t\t\ts.Lay.Delta = r.take(r.uv(uint64(lim.MaxPage)))\n\t\t\t}')
one('if nest && !out.nested() {\n\t\treturn nil, repPQrecipeErr("version %d without a repeated column", ver)\n\t}\n\treturn out, nil', 'if nest && !out.nested() {\n\t\treturn nil, repPQrecipeErr("version %d without a repeated column", ver)\n\t}\n\tif deltaInt && !sawDeltaInt {\n\t\treturn nil, repPQrecipeErr("version %d without a logical delta integer page", ver)\n\t}\n\treturn out, nil')
# Feature inventory, capability exchange, closed old-reader floor and pre-publication auth marker.
one('parquetExtFeature = "pqext"','parquetExtFeature = "pqext"\n\tparquetDeltaIntFeature = "pqintdelta"')
one('pqExt             bool // DF113: a Parquet recipe carries fragment directories or repeated levels','pqExt             bool // DF113: a Parquet recipe carries fragment directories or repeated levels\n\tpqDeltaInt         bool // logical DELTA_BINARY_PACKED recipe flag')
one('need.pqExt = need.pqExt || len(obj.Recipe) > 0 && obj.Kind == repKindParquet && obj.Recipe[0] != repPQrecipeBase(obj.Recipe[0])','need.pqExt = need.pqExt || len(obj.Recipe) > 0 && obj.Kind == repKindParquet && obj.Recipe[0]&(repPQrecipeFrag|repPQrecipeNest) != 0\n\t\tneed.pqDeltaInt = need.pqDeltaInt || len(obj.Recipe) > 0 && obj.Kind == repKindParquet && obj.Recipe[0]&repPQrecipeDeltaInt != 0')
one('authManagedFeature, parquetExtFeature, sourceFeature},','authManagedFeature, parquetExtFeature, parquetDeltaIntFeature, sourceFeature},')
one('x != parquetExtFeature && x != sourceFeature','x != parquetExtFeature && x != parquetDeltaIntFeature && x != sourceFeature')
one('if need.pqExt {\n\t\t\t\taddFeature(parquetExtFeature)\n\t\t\t}', 'if need.pqExt {\n\t\t\t\taddFeature(parquetExtFeature)\n\t\t\t}\n\t\t\tif need.pqDeltaInt {\n\t\t\t\taddFeature(parquetDeltaIntFeature)\n\t\t\t}')
one('{need.pqExt, parquetExtFeature}, {need.source, sourceFeature}', '{need.pqExt, parquetExtFeature}, {need.pqDeltaInt, parquetDeltaIntFeature}, {need.source, sourceFeature}')
# Optional representation roots also need the new durable feature fence. Reuse the existing
# traversal from construction or publication-floor inspection rather than rescan old roots.
one('Descs        map[[32]byte]*repDesc\n}\n\nconst (\n\trepRootMagic', 'Descs        map[[32]byte]*repDesc\n\tpqDeltaInt bool // transient, derived during native construction\n}\n\nconst (\n\trepRootMagic')
one('floor, err := s.repPublicationFloor(r)\n\tif err != nil {\n\t\treturn err\n\t}\n\treturn s.publishRepRootAt(r, floor)', 'floor, deltaInt, err := s.repPublicationFloorFeatures(r)\n\tif err != nil {\n\t\treturn err\n\t}\n\treturn s.publishRepRootAtFeature(r, floor, deltaInt)')
one('func (s *Store) publishRepRootAt(r *repRoot, floor int) error {\n\tvar err error', 'func (s *Store) publishRepRootAt(r *repRoot, floor int) error {\n\tdeltaInt := r.pqDeltaInt\n\tif floor >= storeFormatVersionStructured {\n\t\tvar err error\n\t\t_, deltaInt, err = s.repPublicationFloorFeatures(r)\n\t\tif err != nil { return err }\n\t}\n\treturn s.publishRepRootAtFeature(r, floor, deltaInt)\n}\n\nfunc (s *Store) publishRepRootAtFeature(r *repRoot, floor int, deltaInt bool) error {\n\tvar err error')
one('if err := s.ensureStoreFormat(floor); err != nil {\n\t\treturn err\n\t}\n\ts.rep.mayHaveRoots.Store(true)', 'if err := s.ensureStoreFormat(floor); err != nil {\n\t\treturn err\n\t}\n\tif deltaInt {\n\t\tif err := s.ensureFeature(parquetDeltaIntFeature); err != nil {\n\t\t\treturn err\n\t\t}\n\t}\n\ts.rep.mayHaveRoots.Store(true)')
one('floor, err := repFloorOf(b.env, reach)\n\tif err != nil {\n\t\treturn nil, 0, err\n\t}\n\treturn root, floor, nil','floor, deltaInt, err := repFloorOfFeatures(b.env, reach)\n\tif err != nil {\n\t\treturn nil, 0, err\n\t}\n\troot.pqDeltaInt = deltaInt\n\treturn root, floor, nil')
one('func (s *Store) repPublicationFloor(r *repRoot) (int, error) {\n\tsrc := s.newRepSource(r.Descs, nil)\n\tdefer src.close()\n\tenv := &repEnv{Src: src, Limits: repProdLimits}\n\treach, err := env.reachable(r.Rep)\n\tif err != nil {\n\t\treturn 0, err\n\t}\n\treturn repFloorOf(env, reach)\n}', 'func (s *Store) repPublicationFloor(r *repRoot) (int, error) {\n\tfloor, _, err := s.repPublicationFloorFeatures(r)\n\treturn floor, err\n}\n\nfunc (s *Store) repPublicationFloorFeatures(r *repRoot) (int, bool, error) {\n\tsrc := s.newRepSource(r.Descs, nil)\n\tdefer src.close()\n\tenv := &repEnv{Src: src, Limits: repProdLimits}\n\treach, err := env.reachable(r.Rep)\n\tif err != nil {\n\t\treturn 0, false, err\n\t}\n\treturn repFloorOfFeatures(env, reach)\n}')
a0=o.index('func repFloorOf(env *repEnv, reach *repReach)');z0=o.index('// ---- Mechanically extracted structured codec cores',a0);oldFloor=o[a0:z0];newFloor=oldFloor.replace('func repFloorOf(env *repEnv, reach *repReach) (int, error) {', 'func repFloorOf(env *repEnv, reach *repReach) (int, error) {\n\tfloor, _, err := repFloorOfFeatures(env, reach)\n\treturn floor, err\n}\n\nfunc repFloorOfFeatures(env *repEnv, reach *repReach) (int, bool, error) {\n\tdeltaInt := false',1).replace('return 0, err','return 0, false, err').replace('switch obj.Kind {','if obj.Kind == repKindParquet && len(obj.Recipe) > 0 && obj.Recipe[0]&repPQrecipeDeltaInt != 0 {\n\t\t\tdeltaInt = true\n\t\t}\n\t\tswitch obj.Kind {',1).replace('return 0, fmt.Errorf','return 0, false, fmt.Errorf').replace('return floor, nil','return floor, deltaInt, nil');o=o[:a0]+newFloor+o[z0:]
one('if err := s.publishRepRootAt(root, floor); err != nil {', 'if err := s.publishRepRootAtFeature(root, floor, root.pqDeltaInt); err != nil {')
o=subprocess.run([os.environ.get('GOFMT','gofmt')],input=o,text=True,capture_output=True,check=True).stdout
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
# Preserve exact old unknownFeature and recipe-base oracles without modifying engine.
a=s.index('func (f storeFormat) unknownFeature(');b=s.index('\n// ensureFeature',a);(d/'stock_oracle_test.go').write_text('package main\n'+s[a:b].replace('func (f storeFormat) unknownFeature()', 'func stockUnknownFeature1942(f storeFormat)',1))
