from pathlib import Path
import sys
p=Path(sys.argv[1]); text=p.read_text()
i,j=text.index("func (s *Store) Verify(deep bool)"),text.index("\ntype wholeProofInvalid")
test=text[i:j].replace("func (s *Store) Verify(", "func (s *Store) ma2561OriginalVerify(",1)
Path(sys.argv[3]).write_text('package main\nimport "fmt"\n'+test)
def replace(a,b):
    global text
    assert text.count(a)==1, (a, text.count(a))
    text=text.replace(a,b)
replace("\tkeepWholeOnly bool\n","""	keepWholeOnly bool
	// Verify checks rooted manifest digests in the merge and only needs
	// UUID membership afterward. Stats, GC and other live-set users
	// still need both digest indexes.
	omitManifestLiveDigests bool
""")
replace("\t\tManifestSHA:         map[string][32]byte{},\n", "")
replace("\tres.ManifestSHA = make(map[string][32]byte, len(uniq))\n","""	if !o.omitManifestLiveDigests {
		res.ManifestSHA = make(map[string][32]byte, len(uniq))
	}
""")
replace("\t\t\t\tres.ManifestSHA[st.uuid] = st.sha\n","""				if res.ManifestSHA != nil {
					res.ManifestSHA[st.uuid] = st.sha
				}
""")
replace("""	res.manTbl = newDigestTable(len(res.ManifestSHA))
	for _, sha := range res.ManifestSHA {
		res.manTbl.put(sha, 0)
	}
""","""	if !o.omitManifestLiveDigests {
		res.manTbl = newDigestTable(len(res.ManifestSHA))
		for _, sha := range res.ManifestSHA {
			res.manTbl.put(sha, 0)
		}
	}
""")
replace("keepWholeOnly: deep && testHook == nil})","keepWholeOnly: deep && testHook == nil, omitManifestLiveDigests: true})")
Path(sys.argv[2]).write_text(text)
