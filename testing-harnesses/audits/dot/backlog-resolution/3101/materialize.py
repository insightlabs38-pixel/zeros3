import sys,pathlib
s=pathlib.Path(sys.argv[1]).read_text();k=s.index('// TIFFDecodedPhysicalBlock is the visible portion');assert 'func (v *TIFFPhysicalView) ReadDecodedBlock(' in s[k:]
# Exact sole dependency's TIFF decoder is the final appended implementation.
assert s[k:].rstrip().endswith('return out, nil\n}')
pathlib.Path(sys.argv[2]).write_text(s[:k]+pathlib.Path('studies/3101/decode.go.txt').read_text()+'\n')
