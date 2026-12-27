from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,a[:100]
 s=s.replace(a,b,1)
rep('media ARCHIVE -k K -m M -to DIR -to DIR ... [-label NAME]','media ARCHIVE -k K -m M -to DIR -to DIR ... [-label NAME] [-base ARCHIVE ...]')
rep('''		var to stringsFlag
		f.Var(&to, "to", "")
		f.Parse(args[1:])
		if f.NArg() != 1 || len(to) < 2 {
			usage()
		}
		st, err := writeMedia(f.Arg(0), *k, *m, to, *label)''','''		var to,bases stringsFlag
		f.Var(&to, "to", "")
		f.Var(&bases,"base","")
		f.Parse(args[1:])
		if f.NArg() != 1 || len(to) < 2 {
			usage()
		}
		st, err := writeMediaWithBases(f.Arg(0), *k, *m, to, *label,bases)''')
rep('''	Bytes      int64  `json:"stored_bytes"`
}

// MediumInfo is medium.json.''','''	Bytes      int64  `json:"stored_bytes"`
	BaseNeeds []mediumBaseNeed `json:"base_needs,omitempty"`
}
type mediumBaseNeed struct {
 Archive string `json:"archive_id"`
 Bytes int64 `json:"stored_bytes"`
}

// MediumInfo is medium.json.''')
rep('''	ArchiveBytes int64        `json:"archive_bytes"`
	Label''','''	ArchiveBytes int64        `json:"archive_bytes"`
	Bases []string `json:"base_archive_ids,omitempty"`
	Label''')
rep('''	ArchiveBytes int64        `json:"archive_bytes"`
	K''','''	ArchiveBytes int64        `json:"archive_bytes"`
	Bases []string `json:"base_archive_ids,omitempty"`
	K''')
rep('''func writeMedia(name string, k, m int, dirs []string, label string) (st MediaStats, err error) {''','''func writeMedia(name string, k,m int,dirs []string,label string)(MediaStats,error){
 return writeMediaWithBases(name,k,m,dirs,label,nil)
}
func writeMediaWithBases(name string,k,m int,dirs []string,label string,bases []string)(st MediaStats,err error){''')
rep('''		s, err := openBundles([]string{name}, false)
		if err != nil {
			return err
		}
		defer closeBundles(s)
		a := s.bundles.archives[0]
		info.Archive, info.ArchiveBytes''','''		s, err := openBundles(append(slices.Clone(bases),name), false)
		if err != nil {
			return err
		}
		defer closeBundles(s)
		byID:=map[string]*archiveFile{}
		for _,a:=range s.bundles.archives{byID[hex.EncodeToString(a.id[:])]=a}
		a:=byID[archive]
		if a==nil||len(byID)!=len(s.bundles.archives)||len(s.bundles.files)!=len(s.bundles.archives){return archErr("media: expected only the archive and its base archives")}
		seen:=map[string]bool{archive:true}
		var visit func(*archiveFile)error
		visit=func(x *archiveFile)error{for _,id:=range x.hdr.Bases{if seen[id]{continue};base:=byID[id];if base==nil{return archErr("media: missing base %s",id)};seen[id]=true;info.Bases=append(info.Bases,id);if e:=visit(base);e!=nil{return e}};return nil}
		if err:=visit(a);err!=nil{return err}
		if len(seen)!=len(byID){return archErr("media: an unrelated base archive was supplied")}
		slices.Sort(info.Bases)
		info.Archive, info.ArchiveBytes''')
rep('''			for _, x := range need[a] {
				mr.Bytes += x[1] - x[0]
			}
			for j := range mediaSlices(g, need[a]) {''','''			for _, x := range need[a] {
				mr.Bytes += x[1] - x[0]
			}
			for _,id:=range info.Bases{
			 var n int64;for _,span:=range need[byID[id]]{n+=span[1]-span[0]}
			 if n>0{mr.BaseNeeds=append(mr.BaseNeeds,mediumBaseNeed{Archive:id,Bytes:n})}
			}
			for j := range mediaSlices(g, need[a]) {''')
rep('''st = MediaStats{Set: info.Set, Archive: archive, ArchiveBytes: g.size, K: g.k, M: g.m, Bootstrap: int64(len(boot)), Roots: info.Roots}''','''st = MediaStats{Set: info.Set, Archive: archive, ArchiveBytes: g.size,Bases:slices.Clone(info.Bases), K: g.k, M: g.m, Bootstrap: int64(len(boot)), Roots: info.Roots}''')
# Existing medium.json is forward-compatible advisory metadata; keep complete archive identity and bootstrap unchanged.
rep('''info.BootstrapSHA != m.info.BootstrapSHA || info.Slice != m.info.Slice {''','''info.BootstrapSHA != m.info.BootstrapSHA || info.Slice != m.info.Slice || !slices.Equal(info.Bases,m.info.Bases) {''')
rep('''the archive's README.txt, zs3archive.py, archive.json, catalog and index are readable from this medium alone''','''the archive's README.txt, zs3archive.py, archive.json, catalog and index are readable from this medium alone
                  incremental archives also require the named base archives; root base_needs lists their stored content bytes''')
Path(sys.argv[2]).write_text(s)
