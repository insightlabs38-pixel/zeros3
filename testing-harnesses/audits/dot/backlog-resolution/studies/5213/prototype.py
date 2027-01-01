from pathlib import Path
import sys,subprocess
w=Path(sys.argv[1]);w.mkdir(parents=True,exist_ok=True)
subprocess.run(['python','studies/5208/portable.py',str(w)],check=True)
p=w/'avro.go';s=p.read_text();s=s.replace('size   int             // of fixed','size   int             // of fixed\n        decimal bool\n        precision, scale int',1)
assert 'precision, scale int' in s
anchor='t := &bergAvroType{kind: kind}'
assert s.count(anchor)==1
s=s.replace(anchor,anchor+'''
        if v["logicalType"]=="decimal" && (kind=="fixed"||kind=="bytes"){
            p,pok:=v["precision"].(float64);z,zok:=v["scale"].(float64)
            if !zok && v["scale"]==nil {z=0;zok=true}
            if pok&&zok&&p>=1&&p<=38&&z>=0&&z<=p&&p==float64(int(p))&&z==float64(int(z)){t.decimal=true;t.precision,t.scale=int(p),int(z)}
        }
''',1)
anchor='default:\n\t\t\treturn bergAvroSchema(kind, names, space, depth+1)'
assert s.count(anchor)==1
s=s.replace(anchor,'default:\n            if kind=="bytes"&&t.decimal{return t,nil}\n\t\t\treturn bergAvroSchema(kind, names, space, depth+1)',1)
p.write_text(s)
p=w/'planner.go';s=p.read_text().replace('"math";','"math";"math/big";',1)
anchor='case "float":if len(p)!=4'
assert s.count(anchor)==1
s=s.replace(anchor,'case "float":if len(p)!=4',1)
anchor='default:return nil,iceV3Bad("unsupported partition field type")}}'
assert s.count(anchor)==1
s=s.replace(anchor,'''default:return nil,iceV3Bad("unsupported partition field type")}
 if tt.decimal&&(tt.kind=="fixed"||tt.kind=="bytes"){
   // p is the decoded bytes, not an Avro bytes prefix (handled above).
   if canon,ok:=iceV3Decimal5213(p,tt.precision);ok {
     x.Kind="decimal-scale-"+strconv.Itoa(tt.scale);x.Value=hex.EncodeToString(canon);x.key="m"+strconv.Itoa(tt.scale)+":"+string(canon);x.exact=true
   }
 }
}''',1)
helper='''
// Decimal logical values use a signed big-endian two's-complement integer.
// Keep the minimum signed representation; scale is part of the caller's key.
// A malformed or unqualified logical value must never prune a candidate.
func iceV3Decimal5213(b []byte,precision int)([]byte,bool){
 if len(b)==0||precision<1||precision>38{return nil,false}
 for len(b)>1&&(b[0]==0&&b[1]&0x80==0||b[0]==0xff&&b[1]&0x80!=0){b=b[1:]}
 if len(b)>16{return nil,false}
 var a big.Int;a.SetBytes(b)
 if b[0]&0x80!=0{var mod big.Int;mod.Lsh(big.NewInt(1),uint(8*len(b)));a.Sub(&a,&mod)}
 a.Abs(&a)
 if len(a.String())>precision{return nil,false}
 return b,true
}
'''
s=s.replace('func iceV3PartMatch(',helper+'\nfunc iceV3PartMatch(',1);p.write_text(s)
