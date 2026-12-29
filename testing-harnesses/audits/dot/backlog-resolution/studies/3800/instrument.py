import pathlib,difflib,sys
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
anchor='func (w *VolumeWriter) readStored(p []byte, off int64) error {'
assert old.count(anchor)==1
new=old.replace(anchor,anchor+'\n\tvolStoredReads3800.Add(1);volStoredBytes3800.Add(uint64(len(p)))',1)
p.joinpath('instrument.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
