from pathlib import Path
import sys, subprocess
base,out,stock=map(Path,sys.argv[1:])
interim=out.with_name("readonly-source.interim")
subprocess.run([sys.executable,"ma2561/generate.py",str(base),str(interim),str(stock)],check=True)
subprocess.run([sys.executable,"ma2562/generate.py",str(interim),str(out),str(stock)],check=True)
s=stock.read_text()
i=s.index("func (s *Store) ma2562OriginalVerify(")
s=s[:i]+s[i:].replace("func (s *Store) ma2562OriginalVerify(deep bool)","func (s *Store) ma2566Control(deep, omit, selectJobs bool)",1).replace("omitManifestLiveDigests: true", "omitManifestLiveDigests: omit",1).replace("s.ma2452StockDeepRepresentations(rr, &res)", """if selectJobs {
			s.verifyRepresentationsDeep(rr, &res)
		} else {
			s.ma2452StockDeepRepresentations(rr, &res)
		}""",1)
assert s.count("omitManifestLiveDigests: omit")==1 and s.count("if selectJobs {")==1
stock.write_text(s)
interim.unlink()
