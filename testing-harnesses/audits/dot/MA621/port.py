import hashlib,pathlib,re,subprocess,sys
# Exact three-way base and official closed snapshot, never a moving ref.
aud,prev,up,output=map(pathlib.Path,sys.argv[1:5])
assert [(p.name, hashlib.sha256(p.read_bytes()).hexdigest()) for p in (aud,prev,up)]==[
  ("zeros3.go","c91cb6adcb1e4b09956257f31d74c1bc6c9637f5bfa9592c1f716e960783b803"),
  ("df50-raw.go","de677b0eb3ea112c526a63a288ee86aa685d7e11dc23f75464d1dd9a1f3d72b9"),
  ("df51-raw.go","e240c2497f73b294fac33b661842226c760f05e733b799ead4fe6c2ea3b76f56")]
d=subprocess.run(["git","merge-file","-p","--diff3","-L","MA618","-L","DF50-closed","-L","DF51-closed",*map(str,(aud,prev,up))],capture_output=True,encoding="utf8")
assert d.returncode==7,d.stderr
fresh=up.read_text()
s=d.stdout
def block(s,signature):
 a=s.index(signature)
 assert s.count(signature)==1
 b=s.index("\n}\n",a)+3
 return a,b,s[a:b]
for fn,count in [
 ("func (c *packCompressor) encodeNative(",2),
 ("func selectNativeDictKeep(",3),
]:
 a,b,m=block(s,fn);assert m.count("<<<<<<<")==count
 new=block(fresh,fn)[2]
 assert "trial" in new or "coded" in new
 s=s[:a]+new+s[b:]
 print(f"Use complete upstream body: {fn} ({count} overlaps retired)")
for name in ("rgProducerSums","rgProducerSource"):
 start=f"// BEGIN {name}\n"
 end=f"\n// END {name}"
 la=s.index(start)+len(start);lb=s.index(end,la)
 ra=fresh.index(start)+len(start);rb=fresh.index(end,ra)
 assert s[la:lb].count("<<<<<<<")==1
 s=s[:la]+fresh[ra:rb]+s[lb:]
 print(f"Take generated placeholder before normal regeneration: {name}")
assert not re.search(r"^(<<<<<<<|\|\|\|\|\|\|\||=======|>>>>>>>)",s,re.M)
output.write_text(s)
