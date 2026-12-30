import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text()
# Only the qualified JPEG-LS scalar decoder and encoder's duplicated preset
# normalization blocks are replaced.
start=old.index(' maxval:=(1<<precision)-1;reset:=64\n',old.index('func DecodeExactJPEGLS('))
end=old.index(' rng:=maxval+1;',start)
decode_replacement=''' maxval,t1,t2,t3,reset,ok:=jpegLSExactPreset(precision,preset)
 if !ok{return fail("preset range")}
'''
s=old[:start]+decode_replacement+old[end:]
start=s.index(' maximum:=(1<<precision)-1;reset:=64;',s.index('func EncodeExactJPEGLS('))
end=s.index(' rng:=maximum+1;',start)
encode_replacement=''' maximum,t1,t2,t3,reset,ok:=jpegLSExactPreset(precision,recipe.Preset)
 if !ok{return fail("preset")}
'''
s=s[:start]+encode_replacement+s[end:]
helper='''
// Normalize T.87 C.2.4.1.1 zero-valued default sentinels. The exact original
// encoded preset bytes remain in the source envelope, not this semantic state.
func jpegLSExactPreset(precision int,p [5]int)(maximum,t1,t2,t3,reset int,ok bool){
 if precision<2||precision>16{return}
 maximum=p[0];if maximum==0{maximum=(1<<precision)-1}
 if maximum<1||maximum>=1<<precision{return}
 var d1,d2,d3 int
 if maximum>=128{f:=(min(maximum,4095)+128)/256;d1,d2,d3=f+2,4*f+3,17*f+4
 }else{f:=256/(maximum+1);d1,d2,d3=max(2,3/f),max(3,7/f),max(4,21/f)}
 t1=p[1];if t1==0{t1=d1;if t1<1||t1>maximum{t1=1}}
 if t1<1||t1>maximum{return}
 t2=p[2];if t2==0{t2=d2;if t2<t1||t2>maximum{t2=t1}}
 if t2<t1||t2>maximum{return}
 t3=p[3];if t3==0{t3=d3;if t3<t2||t3>maximum{t3=t2}}
 if t3<t2||t3>maximum{return}
 reset=p[4];if reset==0{reset=64}
 if reset<3||reset>max(255,maximum){return}
 ok=true;return
}
'''
# For explicit default sentinel appearance only, hasPreset is still used as
# duplicate LSE detection and parser grammar. Its zero default state is shared.
s+=helper
q=pathlib.Path(__file__).with_name('native.patch')
q.write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
