import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text()
def sub(s,pattern,replacement):
 s,n=re.subn(pattern,lambda m:replacement,s,count=1);assert n==1,pattern;return s
s=sub(old,r'type EROFSBuildOptions struct \{','type EROFSBuildOptions struct {\n Plain bool // explicit all-plain compatibility representation')
s=sub(s,r'type EROFSBuildResult struct \{','type EROFSBuildResult struct {\n InlineInodes,InlineBytes,PlacementPadding,MetadataZone int64')
s=sub(s,r'type erofsBuildNode struct \{','type erofsBuildNode struct {\n inline int64\n layout byte')
# Replace the writer function only with the separately materialized source.
i=s.index('func (s *Store) FileTreeBuildEROFS(');assert '\nfunc ' not in s[i+1:], 'unexpected trailing declarations'
s=s[:i]+p.joinpath('writer.go.txt').read_text() # writer is appended last on this exact independently qualified source.
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
