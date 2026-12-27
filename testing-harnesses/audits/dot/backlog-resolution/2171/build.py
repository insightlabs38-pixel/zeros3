from pathlib import Path
import difflib
p=Path('/tmp/zs-base223/zeros3.go'); s=p.read_text(); original=s
def replace(a,b):
 global s
 assert s.count(a)==1, (a,s.count(a))
 s=s.replace(a,b,1)
replace('''type psPyMetaInfo struct {
	name, version, requiresPython string
	requires                      []string
}''','''type psPyMetaInfo struct {
	name, version, requiresPython string
	requires                      []string
	metadataVersion               string
	metadataCount, nameCount, versionCount int
	dynamic                       bool
}

// Static sdist metadata is eligible only under the known PEP 643 core metadata
// versions, with unambiguous identity headers and no declared dynamic field.
func (m psPyMetaInfo) staticSDist() bool {
	return m.metadataCount == 1 && m.nameCount == 1 && m.versionCount == 1 &&
		!m.dynamic && (m.metadataVersion == "2.2" || m.metadataVersion == "2.3" ||
			m.metadataVersion == "2.4" || m.metadataVersion == "2.5")
}''')
replace('''		case "name":
			mi.name = val
		case "version":
			mi.version = val
		case "requires-python":''','''		case "name":
			mi.name = val
			mi.nameCount++
		case "version":
			mi.version = val
			mi.versionCount++
		case "metadata-version":
			mi.metadataVersion = val
			mi.metadataCount++
		case "dynamic":
			mi.dynamic = true
		case "requires-python":''')
replace('''	sha256, h1 string
	meta       []byte
	info       psPyMetaInfo''','''	sha256, h1 string
	meta       []byte
	legacySDistSHA string // exact source-set distribution whose immutable head omitted an sdist sidecar
	info       psPyMetaInfo''')
replace('''		it.info = mi
		if it.kind == "wheel" {
			it.meta = b
		}''','''		it.info = mi
		if it.kind == "wheel" || it.kind == "sdist" && mi.staticSDist() {
			it.meta = b
		}''')
# Preserve ordinary historical exported sets' representation. The manifest only
# selects omission; matched body digest is checked by the ordinary source read.
anchor='func (s *Store) psScan(i int, src PackageSource, hostDirs bool)'
idx=s.index(anchor)
s=s[:idx]+'''// An exported historical set is a representation commitment. Do not add a
// new sidecar when reproducing its exact sdist bytes. Raw sources still gain
// static metadata automatically. An invalid or unrelated manifest changes nothing.
func psLegacySDistPaths(raw []byte) map[string]string {
	h, err := parsePackageHead(raw)
	if err != nil { return nil }
	legacy := map[string]string{}
	for _, m := range h.Content {
		metas := map[string]bool{}
		for _, f := range m.Files { if f.Kind == "metadata" { metas[f.Of] = true } }
		for _, f := range m.Files { if f.Kind == "sdist" && !metas[f.Path] { legacy[f.Path] = f.SHA256 } }
	}
	return legacy
}

'''+s[idx:]
replace('''	ref = src
	add := func(rel string, size int64) *psItem {''','''	ref = src
	var manifest []byte
	add := func(rel string, size int64) *psItem {''')
replace('''		ref.Dir = root
		err2 = filepath.WalkDir(root,''','''		ref.Dir = root
		manifest, _ = psReadAll(psDirFS{root}, psHeadFile, psHeadMax)
		err2 = filepath.WalkDir(root,''')
replace('''		ref.Prefix = strings.Trim(src.Prefix, "/")
		err = rd.Walk(ref.Prefix,''','''		ref.Prefix = strings.Trim(src.Prefix, "/")
		manifest, _ = treeReadAll(rd, treeJoin(ref.Prefix, psHeadFile), psHeadMax)
		err = rd.Walk(ref.Prefix,''')
replace('''	slices.SortFunc(items, func(a, b *psItem) int { return strings.Compare(a.rel, b.rel) })
	return items, rd, ref, ignored, err''','''	if legacy := psLegacySDistPaths(manifest); len(legacy) != 0 {
		for _, it := range items { if it.kind == "sdist" { it.legacySDistSHA = legacy[it.target()] } }
	}
	slices.SortFunc(items, func(a, b *psItem) int { return strings.Compare(a.rel, b.rel) })
	return items, rd, ref, ignored, err''')
replace('''	// Into the members.
	var took []psTaken''','''	// A matching old exported set wins over an equivalent raw source's
	// newly derived sidecar, irrespective of source order.
	legacySDist := map[string]string{}
	for _, it := range items {
		if it.kind == "sdist" && it.legacySDistSHA != "" && it.sha256 == it.legacySDistSHA {
			legacySDist[it.target()] = it.sha256
		}
	}
	for _, it := range items {
		if it.kind == "sdist" && legacySDist[it.target()] != "" && legacySDist[it.target()] == it.sha256 { it.meta = nil }
	}
	// Into the members.
	var took []psTaken''')
replace('''		case "wheel":
			sum := sha256.Sum256(it.meta)
			m.Files = append(m.Files, PackageFile{Path: t + ".metadata", Kind: "metadata", Size: int64(len(it.meta)), SHA256: hex.EncodeToString(sum[:]), Of: t})
			if m.Requires == nil {
				m.Requires = it.info.requires
			}
		}''','''		case "wheel", "sdist":
			if it.meta != nil {
				sum := sha256.Sum256(it.meta)
				m.Files = append(m.Files, PackageFile{Path: t + ".metadata", Kind: "metadata", Size: int64(len(it.meta)), SHA256: hex.EncodeToString(sum[:]), Of: t})
			}
			// A member-wide dependency summary remains a wheel summary.
			if it.kind == "wheel" && m.Requires == nil {
				m.Requires = it.info.requires
			}
		}''')
replace('''		if t.it.kind == "wheel" {
			files = append(files, FileTreeOp{Op: "put", Path: t.path + ".metadata", Data: t.it.meta})''','''		if t.it.meta != nil {
			files = append(files, FileTreeOp{Op: "put", Path: t.path + ".metadata", Data: t.it.meta})''')
replace('''		if mf, ok := metas[f.Path]; f.Kind == "wheel" && ok {
			sum := sha256.Sum256(it.meta)''','''		if mf, ok := metas[f.Path]; ok && (f.Kind == "wheel" || f.Kind == "sdist") {
			sum := sha256.Sum256(it.meta)''')
replace('''			if err != nil || hex.EncodeToString(sum[:]) != mf.SHA256 || !bytes.Equal(b, it.meta) || int64(len(b)) != mf.Size {
				bad("%s is not the METADATA of %s", mf.Path, f.Path)''','''			if it.meta == nil || err != nil || hex.EncodeToString(sum[:]) != mf.SHA256 || !bytes.Equal(b, it.meta) || int64(len(b)) != mf.Size {
				bad("%s is not eligible core metadata of %s", mf.Path, f.Path)''')
# Preserve existing wheel requirement; legacy sdist without sidecar remains valid.
d=Path('/tmp/zs-resume/studies/2171');(d/'native.patch').write_text(''.join(difflib.unified_diff(original.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
