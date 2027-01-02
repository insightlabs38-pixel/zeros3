import json,sys,networkx as nx,math
g=nx.read_graphml(sys.argv[1],force_multigraph=True); v={};n=0;und=not g.is_directed()
for l in open(sys.argv[2]):
    o=json.loads(l)
    if 'vertex' in o:
        x=o['vertex']; v[x['id']]=x['key']; w=dict(g.nodes[x['key']]); p=x.get('properties',{}); assert p==w or all(p.get(k)==w[k] for k in w),(p,w)
    elif 'edge' in o:
        x=o['edge']; n+=1; d=g.get_edge_data(v[x['from']],v[x['to']]); p=x.get('properties',{}); d=d[x['key']] if x.get('key') in d else list(d.values())[0]; d={k:y for k,y in d.items() if k!='id'}; assert p==d,(p,d)
assert (len(v),n)==(g.number_of_nodes(),g.number_of_edges()),(len(v),n,g); print('equal to NetworkX:',sys.argv[1].split('/')[-1],len(v),'vertices',n,'edges')
