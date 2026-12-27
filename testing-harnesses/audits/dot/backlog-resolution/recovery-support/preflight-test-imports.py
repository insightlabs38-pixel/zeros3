#!/usr/bin/env python3
"""Cheap diagnostic before huge one-file Go builds; compiler remains authority.
Only standard-library imports with conventional names are checked. Ignore dot
and blank aliases, nonstandard package paths, and version suffix ambiguity.
Strip Go string/rune/comment tokens before looking for package selectors.
"""
import pathlib,re,sys
lex=re.compile(r'//[^\n]*|/\*[\s\S]*?\*/|"(?:\\.|[^"\\])*"|\x60[^\x60]*\x60|\'(?:\\.|[^\'\\])*\'')
group=re.compile(r'(?ms)^\s*import\s*\((.*?)^\s*\)')
entry=re.compile(r'(?m)^\s*(?:(\w+|[._])\s+)?"([^"]+)"\s*(?://[^\n]*)?$')
single=re.compile(r'(?m)^\s*import\s+(?:(\w+|[._])\s+)?"([^"]+)"')
warnings=0
for arg in sys.argv[1:]:
 p=pathlib.Path(arg);s=p.read_text()
 imports=single.findall(s)
 for b in group.findall(s):imports+=entry.findall(b)
 clean=lex.sub(' ',s)
 for alias,path in imports:
  if alias in ['.','_'] or '.' in path.split('/')[0]:continue
  name=alias or path.rsplit('/',1)[-1]
  if not alias and re.fullmatch(r'v[0-9]+',name):continue
  if not re.search(r'\b'+re.escape(name)+r'\s*\.',clean):
   print(f'{p}: possible unused import {path} ({name})')
   warnings+=1
print(f'{len(sys.argv)-1} test files checked; {warnings} possible unused imports; Go compiler is authoritative')
