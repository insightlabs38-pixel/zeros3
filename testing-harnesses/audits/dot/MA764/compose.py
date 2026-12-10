from pathlib import Path
import sys
base=Path(sys.argv[1]+"/zeros3.go").read_text()
df63=Path("df63/zeros3.go").read_text()
s=base
def part(code,a,b):
 p=code.index(a)
 return code[p:code.index(b,p+len(a))]
def merge(a,b,replacement):
 global s
 inc=part(df63,a,b)
 old=part(s,a,b)
 assert old==inc,f"scope differs against DF63: {a}"
 assert replacement!=old,f"unchanged candidate {a}"
 s=s.replace(old,replacement,1)
for num,start,end in [
 (750,"func (r *graphSnapRoot) id()","// graphSnapPrint fingerprints"),
 (752,"func graphSnapPrint(","// graphBuilder collects"),
 (754,"func encodeSnapshotDescriptor(","// decodeSnapshotDescriptor parses"),
 (754,"func (s *Store) scanSnapshotsWithPages(","type snapshotPagesGCReport"),
]:
 code=Path(f"ma{num}/source/zeros3.go").read_text()
 merge(start,end,part(code,start,end))
a="func (s *Store) decodeStoredSnapshot("
b="func (s *Store) publishSnapshot("
p=part(Path("ma759/source/zeros3.go").read_text(),"// snapshotDescriptorDigest hashes",b)
q=part(Path("ma760/source/zeros3.go").read_text(),a,b)
old='\t\treturn readBoundedFile(filepath.Join(dir, hex.EncodeToString(sum[:])), metaPageLimit)'
new=part(q,"\t\tpath := filepath.Join(dir, hex.EncodeToString(sum[:]))","\n\t}, func(")
assert p.count(old)==1 and "return pageScratch.Bytes(), e" in new
p=p.replace(old,new)
rows="\trows, _, err := walkMetadataTree(i.root,"
s0="\t// The walker consumes raw bytes before its next read;"
scratch=part(q,s0,rows)
assert p.count(rows)==1 and "var pageScratch bytes.Buffer" in scratch and "2048" in p
p=p.replace(rows,scratch+rows)
merge(a,b,p)
Path("ma764/source/zeros3.go").write_text(s)
