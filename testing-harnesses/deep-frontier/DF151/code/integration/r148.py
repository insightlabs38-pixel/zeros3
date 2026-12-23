import re
s=open('zeros3.go').read()
def pick(m):
    o,t=m[1],m[2]
    if 'compact [-min-live' in t: return t.split('  export [-gen N]')[0]+o
    if 'minLive: *minLive' in t: return t.replace('asNew: *asNew})','asNew: *asNew, tar: *tarOut})')
    raise SystemExit('unknown conflict:\n'+m[0][:800])
s=re.sub(r'<<<<<<< [^\n]*\n(.*?)=======\n(.*?)>>>>>>> [^\n]*\n',pick,s,flags=re.S); open('zeros3.go','w').write(s)
