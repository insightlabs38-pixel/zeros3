import pathlib,json,datasketches as ds,math
d=pathlib.Path(__file__).parent
rows=[]
for p in sorted((d/'out/sketches').iterdir()):
 lg=int(p.name.rsplit('-',1)[1]);n=ds.compact_theta_sketch.deserialize((p/'native.sketch').read_bytes())
 g=ds.compact_theta_sketch.deserialize((p/'external.sketch').read_bytes())
 u=ds.theta_union(lg_k=lg)
 for q in sorted(p.glob('part-*.sketch')):u.update(ds.compact_theta_sketch.deserialize(q.read_bytes()))
 v=u.get_result(True)
 # Compare all hashes at the smallest threshold, even if selection algorithms differ.
 low=min(n.theta64,g.theta64,v.theta64)
 assert [i for i in n if i<low]==[i for i in g if i<low]==[i for i in v if i<low],p.name
 assert n.is_empty()==g.is_empty()==v.is_empty()
 assert math.isclose(n.get_estimate(),v.get_estimate(),rel_tol=.15) or n.theta64!=v.theta64
 rows.append(dict(name=p.name,native_retained=n.num_retained,external_retained=g.num_retained,python_union_retained=v.num_retained,native_estimate=n.get_estimate(),external_estimate=g.get_estimate(),python_union_estimate=v.get_estimate(),min_theta=low))
assert len(rows)==42
(d/'python-results.json').write_text(json.dumps(rows,indent=2)+'\n')
print("42 cross-language raw sketches; Go exact sets and Python deserialization/union agree below common threshold")
