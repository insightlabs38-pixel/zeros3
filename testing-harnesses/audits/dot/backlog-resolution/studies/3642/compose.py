import pathlib,subprocess,sys
p=pathlib.Path(sys.argv[1]);r=pathlib.Path('studies')
assert subprocess.check_output(['git','hash-object',str(p)],text=True).strip()=='1baf52aba7b0f17a40d9b176629462465becff13'
# Each prerequisite separately verified by its recorded full final patch.
for n in (3632,3634):
 assert (r/str(n)/'out/qualification.exit').read_text().strip()=='0'
# Compose only the raw source changes. The EOF additions are independent
# functions on adjacent lines, so append the second exact declaration after
# applying its other five original hunks; no manual semantic conflict resolution.
def patch(data):
 out=subprocess.run(['patch','--fuzz=0','-p1',str(p)],input=data,text=True,capture_output=True);print(out.stdout,end='');assert out.returncode==0,out.stderr
patch((r/'3632/native.patch').read_text());d=(r/'3634/native.patch').read_text();pos=d.index('@@ -342172,3 ');patch(d[:pos]);s=p.read_text()+'\n'+(r/'3634/root.go.txt').read_text();gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt';p.write_text(subprocess.check_output([gofmt],input=s,text=True));print('exact two-prerequisite raw base',subprocess.check_output(['git','hash-object',str(p)],text=True).strip())
