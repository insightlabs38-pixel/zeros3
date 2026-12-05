import pathlib,random,tempfile,unittest
from tree56 import Graph, Pack, LAYOUTS, MODES, sha
from warm56 import WarmPack
class Assay(unittest.TestCase):
    def test_stable_lookup(self):
        r=random.Random(5610)
        for n in (1,15,63,64,65,513,5191):
            desc=[(sha(bytes([r.randrange(12)])+bytes([i%7])),1+i%311,1+i%7) for i in range(n)]
            # Bytes for one digest must be identical across reused occurrences.
            for alg in LAYOUTS:
                for mode in MODES:
                    g=Graph(alg,mode,desc); assert g.verify()
                    with tempfile.TemporaryDirectory() as d:
                        f=WarmPack(g,pathlib.Path(d)/'p',4)
                        qs=[0,g.total-1]
                        for i in range(0,n,max(1,n//31)):
                            qs += [g.ends[i]-1, g.ends[i-1] if i else 0]
                        for p in qs:
                            import bisect
                            j=bisect.bisect_right(g.ends,p)
                            prior=g.ends[j-1] if j else 0
                            self.assertEqual(f.pick(p),(*g.leaf_entries[j],p-prior))
                        cached=set(f.cache)
                        self.assertLessEqual(len(cached),4)
                        f.close()
    def test_same_bytes_same_tree(self):
        xs=[(sha(str(i%17).encode()),1,8) for i in range(4000)]
        for alg in LAYOUTS:
            for mode in MODES:
                a,b=(Graph(alg,mode,xs) for _ in range(2))
                self.assertEqual(a.root,b.root)
                self.assertEqual(a.nodes,b.nodes)
if __name__=='__main__':unittest.main()
