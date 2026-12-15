const rows = [];
for (const n of [4096, 16384, 65536, 262144])
  for (const shape of ["uniform", "shared-low-bits", "hot-256"]) {
    const slots = 1 << (32-Math.clz32(2*n-1)), mask=slots-1, width=Math.log2(slots);
    const table=new Uint32Array(slots);
    let work=0, peak=0, state=3114, used=0;
    for (let i=0;i<n;i++) {
      state=(Math.imul(state,1664525)+1013904223)>>>0;
      const key=shape==="uniform" ? state>>>10 : shape==="shared-low-bits" ? ((state>>>20)<<10)+511 : state>>>24;
      let at=(Math.imul(key,2654435761)>>>0)>>>(32-width), probes=1;
      while(table[at]!==0&&table[at]!==key+1) {at=(at+1)&mask;probes++;}
      if(table[at]===0) {used++;table[at]=key+1;}
      work+=probes;peak=Math.max(peak,probes);
    }
    rows.push({n,shape,virtualBytes:slots*8,used,avg:Number((work/n).toFixed(3)),max:peak});
  }
console.log(JSON.stringify(rows,null,2));
