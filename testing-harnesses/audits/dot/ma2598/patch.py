from pathlib import Path
import subprocess,sys
out=Path(sys.argv[2]);out.write_bytes(Path(sys.argv[1]).read_bytes())
scan=next(Path('ma2587').glob('*.patch'))
subprocess.run(['patch','--batch','--fuzz=0',str(out),str(scan)],check=True)
s=out.read_text()
prior=Path('ma2581/dir-sync-live-file-descriptor.patch').read_text().splitlines()
kind='// dirSyncInput owns the one open source descriptor used by a transfer'
i=prior.index('+'+kind);j=prior.index(' // runDirSyncWindow transfers, checks and commits one planned window and',i)
helper='\n'.join(line[1:] for line in prior[i:j])+'\n'
needle='// runDirSyncWindow transfers, checks and commits one planned window and'
assert s.count(needle)==1
s=s.replace(needle,helper+needle)
a=s.index('\t\t\tvar open *os.File',s.index('func runDirSyncWindow'))
b=s.index('\t\t\t\tif _, err := open.ReadAt(dst, h.off);',a)
s=s[:a]+'''			var input dirSyncInput
			defer input.close()
			read := func(h dirSyncHolder, sum [32]byte, dst []byte) error {
				open, err := input.forPath(h.job.cfg.LocalPath)
				if err != nil {
					return fmt.Errorf("%w: re-reading chunks for upload: %v", errSyncLocalMutation, err)
				}
'''+s[b:]
out.write_text(s)
