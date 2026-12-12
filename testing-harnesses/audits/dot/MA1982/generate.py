from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
replace('''	buf := make([]byte, 1<<20)
	var off int64
	for off < size {
		data, err := src.Seek(off, seekData)''','''	var workspace []byte
	return copySparseWithWorkspace(dst, src, size, h, &workspace)
}

// copySparseWithWorkspace borrows scratch for this copy only. A sequential
// image traversal can retain it across files; no scratch is needed for holes.
func copySparseWithWorkspace(dst, src *os.File, size int64, h hash.Hash, workspace *[]byte) error {
	var off int64
	for off < size {
		data, err := src.Seek(off, seekData)''')
replace('''		for p := data; p < hole; {
			n := int(min(int64(len(buf)), hole-p))''','''		if data < hole {
			need := int(min(int64(1<<20), hole-data))
			if cap(*workspace) < need {
				*workspace = make([]byte, 1<<bits.Len(uint(max(need, 4<<10)-1)))
			}
		}
		buf := *workspace
		for p := data; p < hole; {
			n := int(min(int64(len(buf)), hole-p))''')
replace('var st captureStats\n\tvar walk','var st captureStats\n\tvar workspace []byte\n\tvar walk')
replace('copyFileSparse(sp, dp, h)','copyFileSparse(sp, dp, h, &workspace)')
replace('func copyFileSparse(src, dst string, h hash.Hash)','func copyFileSparse(src, dst string, h hash.Hash, workspace *[]byte)')
replace('err = copySparse(out, in, fi.Size(), h)','err = copySparseWithWorkspace(out, in, fi.Size(), h, workspace)')
replace('''	image := filepath.Join(opt.Artifact, backupImageDir)
	_, _, err = readBackupInventory''','''	image := filepath.Join(opt.Artifact, backupImageDir)
	var workspace []byte
	_, _, err = readBackupInventory''')
replace('copyFileSparse(filepath.Join(image, filepath.FromSlash(l.path)), to, h)','copyFileSparse(filepath.Join(image, filepath.FromSlash(l.path)), to, h, &workspace)')
p.write_text(s)
