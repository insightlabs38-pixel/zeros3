from pathlib import Path
s=Path('studies/3597/decoder.go.txt').read_text();s=s.replace('func DecodeXZSingleStream(ctx context.Context, r io.ReaderAt, size, want, maxIndex int64, maxDict int, expectedSHA256 string, w io.Writer)', 'func decodeXZSingleMember3613(ctx context.Context, r io.ReaderAt, size, want, maxIndex int64, maxDict int, expectedSHA256 string, w io.Writer, allowUnchecked bool)')
s=s.replace('if check==0&&len(wantSHA)==0{','if check==0&&len(wantSHA)==0&&!allowUnchecked{')
assert 'allowUnchecked bool' in s and '&&!allowUnchecked' in s
print(s)
