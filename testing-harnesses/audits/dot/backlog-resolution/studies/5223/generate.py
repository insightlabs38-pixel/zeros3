from pathlib import Path
import sys
base,output=map(Path,sys.argv[1:]);s=base.read_text()
anchor='size   int             // of fixed'
assert s.count(anchor)==1;s=s.replace(anchor,anchor+'\n        decimal bool\n        precision, scale int',1)
anchor='t := &bergAvroType{kind: kind}';assert s.count(anchor)==1
s=s.replace(anchor,anchor+'''
        if v["logicalType"]=="decimal" && (kind=="fixed"||kind=="bytes"){
            p,pok:=v["precision"].(float64);z,zok:=v["scale"].(float64)
            if !zok && v["scale"]==nil {z=0;zok=true}
            if pok&&zok&&p>=1&&p<=38&&z>=0&&z<=p&&p==float64(int(p))&&z==float64(int(z)){t.decimal=true;t.precision,t.scale=int(p),int(z)}
        }
''',1)
anchor='default:\n\t\t\treturn bergAvroSchema(kind, names, space, depth+1)';assert s.count(anchor)==1
s=s.replace(anchor,'default:\n            if kind=="bytes"&&t.decimal{return t,nil}\n\t\t\treturn bergAvroSchema(kind, names, space, depth+1)',1)
a='\t\t\tdefault:\n\t\t\t\treturn nil, iceV3Bad("unsupported partition field type")\n\t\t\t}\n\t\t}'
assert s.count(a)==1
s=s.replace(a,'''            default:
                return nil, iceV3Bad("unsupported partition field type")
            }
            if tt.decimal&&(tt.kind=="fixed"||tt.kind=="bytes"){
                if canon,ok:=iceV3Decimal5223(p,tt.precision);ok{
                    x.Kind="decimal-scale-"+strconv.Itoa(tt.scale)
                    x.Value=hex.EncodeToString(canon)
                    x.key="m"+strconv.Itoa(tt.scale)+":"+string(canon)
                    x.exact=true
                }
            }
        }''',1)
a='// Returns possible match and proof of exact comparison. Unknown logical byte'
assert s.count(a)==1
s=s.replace(a,'''// iceV3Decimal5223 returns the minimal signed big-endian representation of a
// validated unscaled decimal value. The caller separately binds scale.
func iceV3Decimal5223(b []byte,precision int)([]byte,bool){
 if len(b)==0||precision<1||precision>38{return nil,false}
 for len(b)>1&&(b[0]==0&&b[1]&0x80==0||b[0]==0xff&&b[1]&0x80!=0){b=b[1:]}
 if len(b)>16{return nil,false}
 var a big.Int;a.SetBytes(b)
 if b[0]&0x80!=0{var mod big.Int;mod.Lsh(big.NewInt(1),uint(8*len(b)));a.Sub(&a,&mod)}
 a.Abs(&a)
 if len(a.String())>precision{return nil,false}
 return b,true
}

'''+a,1)
output.write_text(s)
