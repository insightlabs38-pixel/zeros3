from pathlib import Path
import hashlib,sys
p=Path(__file__).parent;base=Path(sys.argv[1]);assert hashlib.sha256(base.read_bytes()).hexdigest()==sys.argv[2]
s=base.read_text()
anchor='// ArrayRead gives the elements of a selection of an array, C order, little endian; with npy as a .npy file.'
assert s.count(anchor)==1
s=s.replace(anchor,(p/'stream.go.part').read_text()+'\n'+anchor,1)
old='''case "b2nd-read":
		id, g := tg(arg[0])
		b, st, err := s.B2NDRead(context.Background(), id, g, arg[1], *box, *npy)
		arrayFail(err)
		if *out != "" {
			arrayFail(os.WriteFile(*out, b, 0644))
			report, err := json.Marshal(st)
			arrayFail(err)
			fmt.Println(string(report))
			return
		}
		_, err = os.Stdout.Write(b)
		arrayFail(err)'''
new='''case "b2nd-read":
 id,g:=tg(arg[0])
 if *out!=""{
  st,err:=s.arrayB2NDWriteFile(context.Background(),id,g,arg[1],*box,*npy,*out);arrayFail(err)
  report,err:=json.Marshal(st);arrayFail(err);fmt.Println(string(report));return
 }
 b,_,err:=s.B2NDRead(context.Background(),id,g,arg[1],*box,*npy);arrayFail(err)
 _,err=os.Stdout.Write(b);arrayFail(err)'''
assert s.count(old)==1
s=s.replace(old,new,1)
(p/'candidate.go.part').write_text(s)
