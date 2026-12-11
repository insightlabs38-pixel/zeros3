"""Deterministic upper-level ZeroS3 offload model. No cloud measurement."""
import heapq

MiB=1<<20

def upload(size,part,depth,bandwidth,rtt):
    if size<=part:
        return rtt+size/bandwidth,1,size
    remaining=size
    arrivals=[]
    t_wire=0
    live=0
    def start(t):
        nonlocal remaining,live
        n=min(remaining,part)
        remaining-=n
        if n:
            heapq.heappush(arrivals,(t+rtt,n))
            live+=n
    for _ in range(depth):start(0)
    tx=0
    held=live
    while arrivals:
        ready,n=heapq.heappop(arrivals)
        t_wire=max(t_wire,ready)+n/bandwidth
        live-=n;tx+=1
        start(t_wire)
        held=max(held,live)
    assert live==remaining==0
    assert t_wire>=size/bandwidth
    # Initiate and complete multipart control calls surround payload work.
    return t_wire+2*rtt,tx+2,held

def wall(size,part,depth,bandwidth,rtt,local_rate,stage):
    t,n,held=upload(size,part,depth,bandwidth,rtt)
    # Serialize full readback and all control calls. Omit CPU/hash,
    # sidecar creation and local-device contention. Local pass savings
    # describe read bytes, not measured disk service time or real overlap.
    t+=2*rtt+size/bandwidth
    if stage=="legacy":
        t+=size/local_rate
    return t,n+2,held

def main():
    sizes=[("1MiB",MiB),("git",7877332),("ffmpeg",11111132),("ma1525",64801772),("256MiB",256*MiB)]
    print("name MiB RTT_ms link_MiB/s legacy_ms stream_ms best_same_mem_over_stream best_calls best_part_MiB best_depth held_MiB best_multipart_over_stream best_multipart_calls")
    for name,size in sizes:
        for RTT,bw in ((1,800),(10,125),(40,25),(40,125),(100,125),(100,800)):
            rtt=RTT/1000;band=bw*MiB
            fixed=wall(size,16*MiB,4,band,rtt,750*MiB,"stream")
            legacy=wall(size,16*MiB,4,band,rtt,750*MiB,"legacy")
            options=[]
            for p in (5,8,12,16,24,32,64):
                for d in (1,2,4,8):
                    if p*d>64:
                        continue
                    z,c,m=wall(size,p*MiB,d,band,rtt,750*MiB,"stream")
                    options.append((z,c,m,p,d))
            ordering=lambda a:(round(a[0],9),a[1],a[2],a[3],a[4])
            z,c,mem,p,d=min(options,key=ordering)
            multi=[v for v in options if v[1]>3]
            mz,mc,*_=min(multi,key=ordering) if multi else (float("nan"),0)
            assert z<= fixed[0]+1e-7
            print(name,round(size/MiB,2),RTT,bw,round(legacy[0]*1000,1),round(fixed[0]*1000,1),round(z/fixed[0],3),c,p,d,round(mem/MiB,2),round(mz/fixed[0],3),mc)

if __name__=="__main__":
    t,n,m=upload(MiB,8*MiB,4,MiB,.128)
    assert abs(t-1.128)<1e-12 and (n,m)==(1,MiB)
    assert abs(upload(16*MiB,8*MiB,2,8*MiB,1)[0]-5)<1e-12
    main()
