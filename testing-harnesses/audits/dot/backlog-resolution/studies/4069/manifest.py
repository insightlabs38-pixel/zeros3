import pathlib,json,sys
p=json.load(open(sys.argv[1]));norm={f['path']:f for f in p['normalizedFiles']};sources=[];shared=[]
for wi,_ in enumerate(p['windows']):shared.append([f for f in p['normalizedFiles']if f['path'].startswith(f'norm/window-{wi}-col-')])
for raw in p['rawFiles']:
 wi=raw['window'];codec=raw['codec'];sources.append({'raw':raw,'map':norm[f'norm/{wi}-{codec}.nr'],'group':wi})
print(json.dumps({'rawFiles':p['rawFiles'],'normalizedFiles':p['normalizedFiles'],'sources':sources,'shared':shared},sort_keys=True,separators=(',',':')))
