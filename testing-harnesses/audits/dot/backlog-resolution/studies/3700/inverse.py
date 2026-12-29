"""0BSD inverse adaptation of XZ Utils v5.8.1 arm.c/powerpc.c.
Original algorithms by Igor Pavlov and Lasse Collin.
Independent streaming reference, not a native decoder or compression default.
"""
def decode_prefix(arch,buf,offset):
    n=len(buf)&~3
    for i in range(0,n,4):
        endian='little' if arch=='arm' else 'big'
        value=int.from_bytes(buf[i:i+4],endian)
        pos=(offset+i)&0xffffffff
        if arch=='arm' and value>>24==0xeb:
            target=value&0xffffff
            value=0xeb000000|((target-((pos+8)>>2))&0xffffff)
        elif arch=='ppc64' and value&0xfc000003==0x48000001:
            translated=((value&0x03fffffc)-pos)&0x03fffffc
            value=0x48000001|translated
        else:continue
        buf[i:i+4]=value.to_bytes(4,endian)
    return n
def stream(arch,data,start,step):
    if start%4:raise ValueError('unaligned starting offset')
    out=bytearray();carry=bytearray();pos=start
    for at in range(0,len(data),step):
        carry.extend(data[at:at+step])
        n=decode_prefix(arch,carry,pos)
        out.extend(carry[:n]);del carry[:n]
        pos=(pos+n)&0xffffffff
        assert len(carry)<4
    out.extend(carry)
    return bytes(out)
