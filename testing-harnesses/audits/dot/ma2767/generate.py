from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func (s *Store) authLegacyFiles(")
b=s.index("\n}\n",a)+3
v=s[a:b]
x="""		ents, err := os.ReadDir(filepath.Join(s.authDir(), sd.Name()))
		if err != nil {
			return nil, err
		}"""
assert v.count(x)==1
v=v.replace(x,"""		path := filepath.Join(s.authDir(), sd.Name())
		var ents []os.DirEntry
		if ma2767Dir {
			f, err := os.Open(path)
			if err != nil {
				return nil, err
			}
			ents, err = f.ReadDir(-1)
			f.Close()
			if err != nil {
				return nil, err
			}
		} else {
			ents, err = os.ReadDir(path)
			if err != nil {
				return nil, err
			}
		}""")
x="""			if sum, err := decodeHexSHA256(name); err == nil && hex.EncodeToString(sum[:1]) == sd.Name() {
				out = append(out, sum)
			}"""
assert v.count(x)==1
v=v.replace(x,"""			if ma2767Digest {
				var sum [32]byte
				if len(name) != 64 {
					continue
				}
				if _, err := hex.Decode(sum[:], []byte(name)); err == nil {
					const alphabet = "0123456789abcdef"
					shard := sd.Name()
					if shard[0] == alphabet[sum[0]>>4] && shard[1] == alphabet[sum[0]&15] {
						out = append(out, sum)
					}
				}
			} else if sum, err := decodeHexSHA256(name); err == nil && hex.EncodeToString(sum[:1]) == sd.Name() {
				out = append(out, sum)
			}""")
i=s.rindex("// authLegacyFiles lists",0,a)
s=s[:i]+"""var ma2767Mode = os.Getenv("MA2767_MODE")
var ma2767Dir = ma2767Mode == "dir" || ma2767Mode == "both"
var ma2767Digest = ma2767Mode == "digest" || ma2767Mode == "both"

"""+s[i:a]+v+s[b:]
Path(sys.argv[2]).write_text(s)
