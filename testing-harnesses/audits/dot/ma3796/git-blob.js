function utf8(s){
 const out=[];
 for(const c of s){
  const cp=c.codePointAt(0);
  if(cp<128)out.push(cp);
  else if(cp<2048)out.push(192|(cp>>>6),128|(cp&63));
  else if(cp<65536)out.push(224|(cp>>>12),128|((cp>>>6)&63),128|(cp&63));
  else out.push(240|(cp>>>18),128|((cp>>>12)&63),128|((cp>>>6)&63),128|(cp&63));
 }
 return Uint8Array.from(out);
}
function sha1(bytes){
 const z=new Uint8Array(Math.ceil((bytes.length+9)/64)*64);
 z.set(bytes);z[bytes.length]=128;
 const view=new DataView(z.buffer);
 view.setUint32(z.length-8,Math.floor(bytes.length/(1<<29)));
 view.setUint32(z.length-4,bytes.length*8);
 const rot=(x,n)=>(x<<n)|(x>>>(32-n));
 let h0=0x67452301,h1=0xefcdab89,h2=0x98badcfe,h3=0x10325476,h4=0xc3d2e1f0;
 const w=new Int32Array(80);
 for(let o=0;o<z.length;o+=64){
  for(let j=0;j<16;j++)w[j]=view.getInt32(o+4*j);
  for(let j=16;j<80;j++)w[j]=rot(w[j-3]^w[j-8]^w[j-14]^w[j-16],1);
  let a=h0,b=h1,c=h2,d=h3,e=h4;
  for(let j=0;j<80;j++){
   let f,k;
   if(j<20){f=(b&c)|(~b&d);k=0x5a827999;}
   else if(j<40){f=b^c^d;k=0x6ed9eba1;}
   else if(j<60){f=(b&c)|(b&d)|(c&d);k=0x8f1bbcdc;}
   else{f=b^c^d;k=0xca62c1d6;}
   const t=(rot(a,5)+f+e+k+w[j])|0;e=d;d=c;c=rot(b,30);b=a;a=t;
  }
  h0=(h0+a)|0;h1=(h1+b)|0;h2=(h2+c)|0;h3=(h3+d)|0;h4=(h4+e)|0;
 }
 return [h0,h1,h2,h3,h4].map(x=>(x>>>0).toString(16).padStart(8,"0")).join("");
}
function gitBlob(s){const raw=utf8(s),hd=utf8("blob "+raw.length+"\0"),b=new Uint8Array(hd.length+raw.length);b.set(hd);b.set(raw,hd.length);return sha1(b);}
if(typeof module!=="undefined") module.exports={utf8,sha1,gitBlob};
