from pathlib import Path
d=Path(__file__).parent;p=d/'source'/'zeros3.go';s=p.read_text()
old='func verifyMetadataArchive(path string, gen *nsGen) (metadataArchiveReport, error) {'
assert s.count(old)==1
p.unlink();p.write_text(s.replace(old, (d/'linear.go.txt').read_text()+'\n'+old.replace('verifyMetadataArchive','ma783Baseline')))
