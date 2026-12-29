import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent
old=pathlib.Path(sys.argv[1]).read_text();s=old
def scope(a,b,needle,repl):
 global s
 i=s.index(a);j=s.index(b,i);z=s[i:j];assert z.count(needle)==1,(a,needle,z.count(needle));s=s[:i]+z.replace(needle,repl,1)+s[j:]
scope('type archiveRoot struct {','func (r archiveRoot) key()', '\tDescriptor string    `json:"descriptor_sha256,omitempty"`','\tDescriptor string    `json:"descriptor_sha256,omitempty"`\n PortableMap string `json:"portable_map,omitempty"`')
scope('type archivePlanner struct {','type archiveFileRef struct {','\tquiet   bool','\tallowVolumeRepeat bool\n\tquiet   bool')
scope('func (p *archivePlanner) volume(','// archiveVolDiff', 'func (p *archivePlanner) volume(r, base *VolumeReader) error {','func (p *archivePlanner) volume(r,base *VolumeReader)error{return p.volumeMapped(&archiveRoot{},r,base,true)}\nfunc (p *archivePlanner) volumeMapped(root *archiveRoot,r, base *VolumeReader,fixed bool) error {')
scope('func (p *archivePlanner) volumeMapped(','// archiveVolDiff', '\tconst window = 1 << 14 // blocks','''    if used,e:=p.repeatVolumeCatalog(root,r,base,fixed,&m);e!=nil{return e}else if used{return p.volumeNodes(r.root)}
\tconst window = 1 << 14 // blocks''')
scope('func planArchive(','func (p *archivePlanner) roots(', 'pinned func()) (p *archivePlanner, err error)', 'pinned func(), volumeRepeat ...bool) (p *archivePlanner, err error)')
scope('func planArchive(','func (p *archivePlanner) roots(', 'p = &archivePlanner{s: s, bases: bases,','p = &archivePlanner{s: s, bases: bases, allowVolumeRepeat: !fixed&&len(volumeRepeat)>0&&volumeRepeat[0],')
scope('func planArchive(','func (p *archivePlanner) roots(', '\t\t\tr.Base = roots[i].Base','\t\t\tr.Base = roots[i].Base\n            r.PortableMap=roots[i].PortableMap')
scope('func (p *archivePlanner) roots(','// recordList', 'p.volume(hold.vols[volKey(r.ID, r.Generation)], pins.vols[volKey(r.ID, from)])','p.volumeMapped(r,hold.vols[volKey(r.ID, r.Generation)], pins.vols[volKey(r.ID, from)],fixed)')
scope('type archiveOptions struct {','// writeArchive writes','\tplan    bool','\tlegacyVolumeMap bool\n\tplan    bool')
scope('func writeArchive(','func ', 'opt.pinned)', 'opt.pinned,!opt.legacyVolumeMap)') if False else None
# The next function name may occur in comments, use precise text and assert unique.
needle='planArchive(s, bases, roots, false, opt.codec, workers, hold, baseHold, opt.pinned)'
assert s.count(needle)==1;s=s.replace(needle,needle[:-1]+',!opt.legacyVolumeMap)')
needle='f != archiveWoven && f != archiveHistory && f != archiveTreeMeta && f != changesFeature && f != archiveSettings'
assert s.count(needle)==1;s=s.replace(needle,needle+' && f != archiveVolumeRepeatFeature')
# Header feature/marker agreement: root-specific, not inferred on replay from current heuristics.
needle='\tslices.SortFunc(a.blocks, func(x, y archiveRow) int { return cmp.Compare(x.first, y.first) })'
assert s.count(needle)==1;s=s.replace(needle,'''    hasRepeat:=false
    for _,r:=range h.Roots{
      if r.PortableMap==""{continue}
      if r.Kind!="volume"||r.Base!=""||r.PortableMap!=archiveVolumeRepeatMap{return bad("invalid portable volume map")}
      hasRepeat=true
    }
    if hasRepeat!=slices.Contains(h.Features,archiveVolumeRepeatFeature){return bad("portable volume map feature mismatch")}
'''+needle)
# Optional conventional compatibility path in archive CLI, plan and remote.
needle='         -plan           write nothing, say what the archive would hold and what of a scope it cannot'
assert s.count(needle)==1;s=s.replace(needle,needle+'\n         -legacy-volume-map   use the original portable volume map for older readers')

a=s.index('case "create":',s.index('func archiveCommand(')) if 'func archiveCommand(' in s else -1
# use the unique exact create call and closest preceding case
call='createArchive(*dir, from, base, *all, roots, whole, *out, codec)'
assert s.count(call)==1
pos=s.index(call);a=s.rfind('case "create":',0,pos);b=s.index('\n\tdefault:',pos);z=s[a:b]
needle='\t\tcompression := f.String("compression", "lzma", "")';assert z.count(needle)==1
z=z.replace(needle,needle+'\n        legacyVolumeMap:=f.Bool("legacy-volume-map",false,"write legacy portable volume maps")')
needle='\t\t\tq := url.Values{"compression": {*compression}}';assert z.count(needle)==1
z=z.replace(needle,needle+'\n            if *legacyVolumeMap{q.Set("legacy-volume-map","1")}')
z=z.replace(call,call[:-1]+',*legacyVolumeMap)')
s=s[:a]+z+s[b:]
needle='archiveOptions{codec: codec, workers: 1, pinned: release, plan: q.Get("plan") == "1"}'
assert s.count(needle)==1;s=s.replace(needle,'archiveOptions{codec: codec, workers: 1, pinned: release, plan: q.Get("plan") == "1",legacyVolumeMap:q.Get("legacy-volume-map")=="1"}')
scope('func createArchive(','// archiveReadme', 'out string, codec uint8) (st ArchiveStats, err error)', 'out string, codec uint8, legacyVolumeMap ...bool) (st ArchiveStats, err error)')
scope('func createArchive(','// archiveReadme', 'archiveOptions{plan: true}', 'archiveOptions{plan:true,legacyVolumeMap:len(legacyVolumeMap)>0&&legacyVolumeMap[0]}')
scope('func createArchive(','// archiveReadme', 'archiveOptions{codec: codec}', 'archiveOptions{codec:codec,legacyVolumeMap:len(legacyVolumeMap)>0&&legacyVolumeMap[0]}')
# Embedded normative format text.
needle='            names is a hole. With "base", the generation of that number comes first and the rows change it.'
assert s.count(needle)==1;s=s.replace(needle,needle+'''
            A full volume with portable_map "repeat-v1" in its archive.json root (feature "volume-repeat") may
            also have [offset, length, "r", record, phase, period]: repeat that single record (exactly period bytes)
            from phase modulo period. Period is positive and phase is in [0, period). A root with a base keeps
            the legacy map. Readers must refuse an unknown feature.''')
# Existing Python reader feature and marker agreement.
needle='{"woven", "history", "treemeta", "settings"}'
assert s.count(needle)==1;s=s.replace(needle,'{"woven", "history", "treemeta", "settings", "volume-repeat"}')
needle='        self.blocks = sorted((r[3], r) for r in self.rows if r[0] == BLOCK)'
assert s.count(needle)==1;s=s.replace(needle,'''        repeated = [r for r in self.head["roots"] if r.get("portable_map")]
        if any(r["kind"] != "volume" or r.get("base") or r["portable_map"] != "repeat-v1" for r in repeated):
            raise ValueError("invalid portable volume map")
        if bool(repeated) != ("volume-repeat" in self.head["features"]):
            raise ValueError("portable volume map feature mismatch")
'''+needle)
# Marker validation is tied to the actual root descriptor within this archive.
needle='''        for a in self.order():
            files = {}
            for l in a.lines():'''
assert s.count(needle)==1;s=s.replace(needle,'''        for a in self.order():
            files = {}
            maps = {(r["id"], r.get("generation", 0)): r.get("portable_map") for r in a.head["roots"] if r["kind"] == "volume"}
            for l in a.lines():''')
needle='''                elif t == "map":
                    rows += [(a, r) for r in l["rows"]]'''
assert s.count(needle)==1;s=s.replace(needle,'''                elif t == "map":
                    for row in l["rows"]:
                        if len(row) == 6 and row[2] == "r" and maps.get(cur) != "repeat-v1":
                            raise ValueError("repeat row outside its declared root")
                        rows.append((a, row))''')
# New direct selected range path; leave existing tree woven semantics untouched.
needle='''        if row[2] == "w":
            for at, b in self.woven(a, row):'''
assert s.count(needle)==1;s=s.replace(needle,'''        if row[2] == "r":
            off, n, _, rec, phase, period = row
            if ("volume-repeat" not in a.head["features"] or not isinstance(period, int) or period <= 0
                    or not isinstance(phase, int) or not 0 <= phase < period or n <= 0):
                raise ValueError("invalid repeat row")
            start, end = max(off, lo), min(off + n, hi)
            if start >= end:
                return
            source = self.data(a, rec)
            if len(source) != period:
                raise ValueError("repeat record length")
            pos = (phase + start - off) % period
            while start < end:
                k = min(end - start, 1 << 20)
                first = min(k, period - pos)
                rest = k - first
                b = source[pos:pos + first] + source * (rest // period) + source[:rest % period]
                yield start, b
                start, pos = start + k, (pos + k) % period
            return
        if row[2] == "w":
            for at, b in self.woven(a, row):''')
needle='''        starts[i:j] = [off] if len(r) == 4 else []
        if len(r) == 4:'''
assert s.count(needle)==1;s=s.replace(needle,'''        data = len(r) == 4 or len(r) == 6 and r[2] == "r"
        starts[i:j] = [off] if data else []
        if data:''')
s+='\n'+p.joinpath('period.go.txt').read_text()+'\n'+p.joinpath('catalog.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
