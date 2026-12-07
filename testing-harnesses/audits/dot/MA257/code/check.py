import pathlib,re,sys
root=pathlib.Path(sys.argv[1])
fields=('FeatureHits','FeatureMisses','ShortlistHits','ShortlistMisses','EstimateHits','EstimateMisses','OptionHits','OptionMisses','Written','WrittenBytes','Corrupt')
for fixture in ('dev','holdout'):
    proof=[]
    for arm in ('baseline','rewritten'):
        s=(root/(fixture+'-'+arm+'.log')).read_text()
        assert '\nPASS\n' in s
        graph=re.search(r'graph=([0-9a-f]{64})',s)[1]
        counters=tuple(int(re.search(r'\b'+k+r':(\d+)',s)[1]) for k in fields)
        proof.append((graph,counters))
    assert proof[0]==proof[1]
    d=(root/(fixture+'-wire.log')).read_text()
    before,after=map(int,re.search(r'blocks=(\d+):(\d+)',d).groups())
    assert before==after
    print(fixture,proof[0],d.strip())
