"""Benign isolated Python workloads, file telemetry only inside provided stdlib."""
import os,sys
root=os.path.abspath(sys.argv[1]);task=sys.argv[2]
seen=set()
def hook(event,args):
 if event!='open' or not args:return
 p=args[0]
 if not isinstance(p,(str,bytes)):return
 p=os.fsdecode(p);p=os.path.abspath(p)
 if p.startswith(root+os.sep) and '/site-packages/' not in p:seen.add(p)
sys.addaudithook(hook)
tasks={
'json':'import json; assert json.loads(json.dumps({"n":[1,2,3]}))["n"]==[1,2,3]',
'csv':'import csv,io; assert list(csv.reader(io.StringIO("x,y\\n1,2\\n")))[1]==["1","2"]',
'gzip':'import gzip; assert gzip.decompress(gzip.compress(b"fixture"*100))==b"fixture"*100',
'zip':'import zipfile,io; b=io.BytesIO(); z=zipfile.ZipFile(b,"w");z.writestr("x","payload");z.close();assert zipfile.ZipFile(b).read("x")==b"payload"',
'tar':'import tarfile,io; b=io.BytesIO(); tf=tarfile.open(fileobj=b,mode="w:gz");x=tarfile.TarInfo("a");x.size=3;tf.addfile(x,io.BytesIO(b"abc"));tf.close();b.seek(0);assert tarfile.open(fileobj=b).extractfile("a").read()==b"abc"',
'xml':'import xml.etree.ElementTree as e;assert e.fromstring("<x><y>1</y></x>").find("y").text=="1"',
'sqlite':'import sqlite3; c=sqlite3.connect(":memory:");c.execute("create table t(n)");c.execute("insert into t values(2)");assert c.execute("select sum(n) from t").fetchone()[0]==2',
'decimal':'import decimal; assert decimal.Decimal("0.1")+decimal.Decimal("0.2")==decimal.Decimal("0.3")',
'regex':'import re; assert re.findall(r"[a-z]+","a 12 b")==["a","b"]',
'asyncio':'import asyncio;asyncio.run(asyncio.sleep(0))',
'url':'from urllib.parse import urlsplit; assert urlsplit("https://example.invalid/a").path=="/a"',
'unittest':'import unittest;assert unittest.TestSuite().countTestCases()==0',
'email':'from email.parser import Parser; assert Parser().parsestr("Subject: fixture\\n\\nhello")["Subject"]=="fixture"',
'html':'import html;assert html.unescape("a&amp;b")=="a&b"',
'tokenize':'import tokenize,io;assert len(list(tokenize.tokenize(io.BytesIO(b"x=1\\n").readline)))>0',
'ast':'import ast;assert ast.literal_eval("[1,2]")==[1,2]',
'difflib':'import difflib;assert difflib.SequenceMatcher(None,"abc","abc").ratio()==1',
'stats':'import statistics;assert statistics.median([1,2,3])==2'}
exec(tasks[task],{})
mods=set()
for v in tuple(sys.modules.values()):
 p=getattr(v,'__file__',None)
 if isinstance(p,str):
  p=os.path.abspath(p)
  if p.startswith(root+os.sep) and '/site-packages/' not in p:mods.add(p)
# Captured opens are attempts. Only existing regular files are modeled.
opened=sorted(os.path.relpath(p,root)for p in seen if os.path.isfile(p))
loaded=sorted(os.path.relpath(p,root)for p in mods if os.path.isfile(p))
# Import the serializer after the measured task and after freezing its event sets.
import json
print(json.dumps(dict(task=task,opened=opened,loaded=loaded)))
