from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:3])
mode=sys.argv[3]
s=a.read_text()
i=s.index('func syncTree(root string) error {')
j=s.index('\n// ---- status',i)
stock=s[i:j]
assert 'filepath.WalkDir' in stock and 'return syncDir(p)' in stock
if mode=='stock':
 f=stock.replace('return syncDir(p)','ma4568Synced(p)\n\t\t\treturn syncDir(p)')
else:
 f='''func syncTree(root string) error {
	info, err := os.Lstat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return syncTreeDirs(root)
}

// Only directories need to survive the listing, and their lexical order
// remains the same as the restore's original walk.
func syncTreeDirs(root string) error {
	f, err := os.Open(root)
	if err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	var dirs []string
	for {
		entries, err := f.ReadDir(128)
		if err != nil && err != io.EOF {
			f.Close()
			return err
		}
		for _, e := range entries {
			if e.IsDir() {
				dirs = append(dirs, e.Name())
			}
		}
		if err == io.EOF {
			break
		}
	}
	f.Close()
	slices.Sort(dirs)
	for _, d := range dirs {
		if err := syncTreeDirs(filepath.Join(root, d)); err != nil {
			return err
		}
	}
	return nil
}

'''
 if mode=='probe':
  f=f.replace('if err := f.Sync(); err != nil {','ma4568Synced(root)\n\tif err := f.Sync(); err != nil {')
s=s[:i]+f+s[j:]
if mode!='clean':
 s+='\nvar ma4568Synced = func(path string) {}\n'
b.write_text(s)
