import pathlib,sys,difflib
s=pathlib.Path(sys.argv[1]).read_text();f=pathlib.Path(sys.argv[2]).read_text();d=pathlib.Path(sys.argv[3]);new=f.replace('const ncNumcoreFileStride = 64','const ncNumcoreFileStride = 64\nconst ncNumcoreFileMinTensors = 256').replace('if nt > ncNumcoreFileStride {','if nt >= ncNumcoreFileMinTensors {').replace('if i > 0 && i%ncNumcoreFileStride == 0 {','if nt >= ncNumcoreFileMinTensors && i > 0 && i%ncNumcoreFileStride == 0 {')
# Final source includes updated producer constants; use the validated old original candidate source for a patch without precomputed producer identity changes.
assert new!=f and new.count('nt >= ncNumcoreFileMinTensors')==2
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
