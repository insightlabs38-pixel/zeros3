import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();marker='\t\t\tif len(hdr) < 4 || string(hdr[:4]) != "PAR1" {';assert marker in s;s=s.replace(marker,'''            if len(hdr)>=4&&(string(hdr[:4])=="II*\\x00"||string(hdr[:4])=="MM\\x00*"||string(hdr[:4])=="II+\\x00"||string(hdr[:4])=="MM\\x00+"){
                cuts,need,ok:=tiffPrefixPhysicalCuts(hdr);if need&&!eof&&len(hdr)<cdcPQHeaderMax{wait();return};if ok{w.places=append(w.places,cuts...)};w.state=pqDone;return
            }
'''+marker,1);idx=s.index('// pqHeaderLike returns the first offset in b');s=s[:idx]+pathlib.Path('studies/3094/recognizer.go.txt').read_text()+'\n'+s[idx:];pathlib.Path(sys.argv[2]).write_text(s)
