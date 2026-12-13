from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace("MA2763","MA2765").replace("ma2763","ma2763")
s=s.replace("var grown, tailRead, allocated uint64","var allocated uint64").replace("\t\tvar got int64\n","")
s=s.replace("\t\tma2763TailBytes = &got\n","").replace("\t\tma2763TailBytes = nil\n","")
s=s.replace("\t\ttailRead += uint64(got)\n","").replace("\t\tif got != 0 {\n\t\t\tgrown++\n\t\t}\n","")
s=s.replace("\tif grown < rounds-2 {\n\t\tt.Fatal(\"not enough incremental reads\", grown)\n\t}\n","")
s=s.replace('pair=%s grown=%d read=%d alloc=', 'pair=%s alloc=').replace('os.Getenv("MA2765_PAIR"), grown, tailRead, allocated','os.Getenv("MA2765_PAIR"), allocated')
assert all(x not in s for x in ("ma2763TailBytes","grown","tailRead"))
Path(sys.argv[2]).write_text(s)
