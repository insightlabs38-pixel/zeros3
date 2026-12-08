from pathlib import Path
import hashlib,re,sys
old,new=map(lambda p:Path(p).read_bytes(),sys.argv[1:3])
assert hashlib.sha256(old).hexdigest()=='9d83faaa1d22e510da8dbac625d47932b92b46085b478292aca2457ba0e3e75e'
assert hashlib.sha256(new).hexdigest()=='ca40ad5eefcb06cb7b6ad2f2a887097a8c1b1ba13304cb33f33bce42b0fc2d93'
old,new=old.decode(),new.decode()
def grab(s,tag,mode='block'):
 m=list(re.finditer(r'^'+re.escape(tag),s,re.M)); assert len(m)==1,(tag,len(m))
 a=m[0].start()
 if mode=='line': b=s.index('\n',a)
 elif mode=='const': b=s.index('\n)',a)+2
 else: b=s.index('\n}',a)+2
 return s[a:b]
def typename(s,n):
 return grab(s,f'type {n} struct')
def func(s,signature,mode='block'):
 return grab(s,'func '+signature,mode)
out=['package main','import("fmt";"slices";"strings")']
for typ,first in [('tier','tierHot tier'),('rootScope','scopeCurrent rootScope')]:
 out.append(grab(new,f'type {typ} uint8','line'));out.append(grab(new,'const (\n\t'+first,'const'))
out+= [grab(new,'var builtinScopeTiers =','line'),func(new,'(t tier) String()','line'),func(new,'parseTier('),
       func(new,'(r rootScope) String()'),func(new,'parseScope('),typename(new,'tierPolicyRule'),grab(new,'type tierPolicy struct{','line')]
for n in ('resolvedRule','tierResolver','tierBucketIndex620','tierScopeIndex620'):
 out.append(typename(new,n))
out.extend(func(new,n) for n in ('buildTierScope620(','(x *tierScopeIndex620) resolve(','(p tierPolicy) resolver(','(rs *tierResolver) resolve('))
out += [grab(old,'type tierResolver struct{','line').replace('tierResolver','oldTierResolver'),func(old,'(p tierPolicy) resolver(').replace('resolver()','oldResolver()').replace('tierResolver','oldTierResolver'),
        func(old,'(rs tierResolver) resolve(').replace('tierResolver','oldTierResolver')]
Path(sys.argv[3]).write_text('\n\n'.join(out)+'\n')
