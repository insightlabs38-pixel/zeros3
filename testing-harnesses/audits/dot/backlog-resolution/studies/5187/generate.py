from pathlib import Path
import sys,hashlib
p=Path(sys.argv[1]);b=p.read_bytes();assert hashlib.sha256(b).hexdigest()=='7919377f397b17e156f183c3cb35de22812228d5f316a9194499e73effe4c51f'
s=b.decode()
a='  inventory ID -out FILE [-gen N]            verified components of one retained local root (offline)'
assert s.count(a)==1;s=s.replace(a,a+'\n  inventory-sketch ID -out FILE -cells N [-seed HEX] [-gen N]  bounded offline receiver inventory sketch\n  inventory-reconcile ID -sketch FILE -out FILE [-gen N]     exact receiver receipt from one selected sender root (offline)')
a='if cmd == "inventory" {\n\t\trunRecordsInventory(args[1:])\n\t\treturn\n\t}'
assert s.count(a)==1;s=s.replace(a,a+'\n if cmd=="inventory-sketch"||cmd=="inventory-reconcile"{runRecordsSketch(args[1:],cmd=="inventory-reconcile");return}')
s+='\n'+Path('studies/5187/algorithm.inc').read_text()+'\n'+Path('studies/5187/native.inc').read_text()
Path(sys.argv[2]).write_text(s)
