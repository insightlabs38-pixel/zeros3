import pathlib,sys,subprocess,difflib
p=pathlib.Path(sys.argv[1]);s=p.read_text()
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
s2=s
a=s2.index('func parseDeflateTranslate(');b=s2.index('\n\tif m.BaseSize < 18',a)
prefix='''func parseDeflateTranslate(raw []byte) (*deflateTranslatePlan, error) {
	if len(raw) < 5 || len(raw) > repDirectMax || raw[4]&^translateCompactBit > translateRelativeMode {
		return nil, errDeflateTranslate
	}
	mode := raw[4]&^translateCompactBit
	p := &deflateTranslatePlan{baseOffset: int(binary.LittleEndian.Uint32(raw)), corrected: mode == 1, mode: mode}
	m := &p.index
	if raw[4]&translateCompactBit == 0 {
		plain, err := xdInflate(raw[5:], 4<<20)
		if err != nil { return nil, err }
		if err := json.Unmarshal(plain,m);err!=nil{return nil,err}
	} else {
		if len(raw)<7||raw[5]>1{return nil,errDeflateTranslate}
		plain:=raw[6:]
		if raw[5]==1{var err error;plain,err=xdInflate(plain,4<<20);if err!=nil{return nil,err}}
		if len(plain)>4<<20{return nil,errDeflateTranslate}
		if err:=translateCompactUnpack(plain,m);err!=nil{return nil,err}
	}
'''
# Keep the exact ordinary semantic validator body after the parse boundary.
s2=s2[:a]+prefix+s2[b:]
a='''	index, err := json.Marshal(idx)
	if err != nil {
		return nil, nil, translateCompileStats{}, err
	}
	wire := binary.LittleEndian.AppendUint32(nil, uint32(baseHeader))
	wire = append(wire, encoding)
	wire = append(wire, xdDeflate(index, packPriceLevel)...)
	if len(wire) > repDirectMax {
		return nil, nil, stats, errDeflateTranslate
	}'''
b='''	wire,err:=translateRecipeWire(&idx,members,baseHeader,encoding)
	if err!=nil{if errors.Is(err,errRepLimit){err=errDeflateTranslate};return nil,nil,stats,err}'''
assert s2.count(a)==1;s2=s2.replace(a,b)
a='''	index, err := json.Marshal(idx)
	if err != nil {
		return nil, err
	}
	recipe := binary.LittleEndian.AppendUint32(nil, 10)
	recipe = append(recipe, translateRelativeMode)
	recipe = append(recipe, xdDeflate(index, packPriceLevel)...)
	if len(recipe) > repDirectMax || len(index) > 4<<20 {
		return nil, fmt.Errorf("%w: detached index is %d bytes on disk and %d bytes expanded", errRepLimit, len(recipe), len(index))
	}'''
b='''	recipe,err:=translateRecipeWire(&idx,members,10,translateRelativeMode)
	if err!=nil{return nil,err}'''
assert s2.count(a)==1;s2=s2.replace(a,b)
# Explicit capability and format requirement mirrors relative-mode paths.
for a,b in [
 ('deflateTranslateRelativeFeature, zipSeekFeature','deflateTranslateRelativeFeature, deflateTranslateCompactFeature, zipSeekFeature'),
 ('x != deflateTranslateRelativeFeature && x != zipSeekFeature','x != deflateTranslateRelativeFeature && x != deflateTranslateCompactFeature && x != zipSeekFeature'),
 ('{need.translateRelative, deflateTranslateRelativeFeature}, {need.zipSeek','{need.translateRelative, deflateTranslateRelativeFeature}, {need.translateCompact, deflateTranslateCompactFeature}, {need.zipSeek'),
 ('''			if need.translateRelative {
				addFeature(deflateTranslateRelativeFeature)
			}''','''			if need.translateRelative {
				addFeature(deflateTranslateRelativeFeature)
			}
			if need.translateCompact {
				addFeature(deflateTranslateCompactFeature)
			}'''),
 ('''	translateRelative bool // DF2: sparse arithmetic distance corrections''','''	translateRelative bool // DF2: sparse arithmetic distance corrections
	translateCompact  bool // compact translation metadata layout'''),
 ('''		need.translateRelative = need.translateRelative || obj.Kind == repKindDeflateTranslate && len(obj.Recipe) >= 5 && obj.Recipe[4] == translateRelativeMode''','''		if obj.Kind == repKindDeflateTranslate && len(obj.Recipe)>=5 {
			need.translateRelative = need.translateRelative || obj.Recipe[4]&^translateCompactBit == translateRelativeMode
			need.translateCompact = need.translateCompact || obj.Recipe[4]&translateCompactBit != 0
		}''')
]:
 assert s2.count(a)==1,a;s2=s2.replace(a,b)
s2+='\n'+pathlib.Path('studies/3630/compact.go.txt').read_text()
# Exact owner is gofmt-clean; apply the matching Go1.27 formatter.
s2=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s2,text=True)
pathlib.Path('studies/3630/native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),s2.splitlines(True),'a/zeros3.go','b/zeros3.go')))
