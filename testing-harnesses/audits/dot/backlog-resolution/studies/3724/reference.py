"""Exact real optimizer-cut payload transition, modeled interruption only."""
import hashlib,json,pathlib,struct,sys
def sha(b): return hashlib.sha256(b).hexdigest()
def xors(xs):
    n=len(xs[0]);v=0
    for x in xs:
        assert len(x)==n
        v^=int.from_bytes(x,'little')
    return v.to_bytes(n,'little')
def parse(p,pin):
    b=p.read_bytes();assert sha(b)==pin['sha256']
    n=struct.unpack_from('<Q',b)[0]; h=json.loads(b[8:8+n]);d=b[8+n:]
    for name,info in h.items():
        if name=='__metadata__':continue
        a,z=info['data_offsets'];assert sha(d[a:z])==pin['tensors'][name]
    return b[:8+n],d
root=pathlib.Path(sys.argv[1]);pins={(x['seed'],x['cut']):x for x in json.loads(pathlib.Path(sys.argv[2]).read_text())}
rows=[]
for seed in (17,43,91):
    oldhdr,old=parse(root/f'{seed}-4'/'state.safetensors',pins[seed,4]);newhdr,new=parse(root/f'{seed}-5'/'state.safetensors',pins[seed,5])
    assert len(old)==len(new)
    for page in (4096,16384):
      for width in (4,8,16):
        def split(data):
            p=[data[i:i+page].ljust(page,b'\0') for i in range(0,len(data),page)]
            return [p[i:i+width] for i in range(0,len(p),width)]
        a,b=split(old),split(new)
        assert len(a)==len(b)
        states=[list(g) for g in a];parity=[xors(g) for g in a];p2=xors(parity)
        exact_cuts=missing_page=host_parity_cases=stale=0
        for index,(go,gn) in enumerate(zip(a,b)):
          page_count=len(go)
          # Each group advances one chunk at a time, while the current parity
          # buffer is kept separately from the proposed parity.
          live=states[index];active=parity[index]
          for j,after in enumerate(gn):
            undo=live[j]; assert undo==go[j]
            assert active==xors(live)
            scratch=xors([active,undo,after])
            for phase in ('before-write','after-write','after-parity','after-marker'):
              work=live.copy()
              if phase!='before-write':work[j]=after
              committed=phase=='after-marker'
              authoritative=scratch if committed else active
              expected=gn[:j+int(committed)]+go[j+int(committed):]
              # Undo restores the uncommitted page before using old parity.
              if not committed:work[j]=undo
              assert work==expected and xors(work)==authoritative
              expected_hashes=[sha(x) for x in expected]
              exact_cuts+=1
              for lost in range(page_count):
                got=work.copy();got[lost]=None
                got[lost]=xors([authoritative]+[v for v in got if v is not None])
                assert sha(got[lost])==expected_hashes[lost] and got==expected;missing_page+=1
                # Old/new parity mix cannot silently pass the full expected page set.
                if active!=scratch:
                  wrong=active if committed else scratch
                  got[lost]=xors([wrong]+[v for i,v in enumerate(got) if i!=lost])
                  assert sha(got[lost])!=expected_hashes[lost] and got!=expected;stale+=1
            live[j]=after;active=scratch
          assert live==gn and active==xors(gn)
          # Second tier protects the host parity vector only at group-visible boundaries.
          old_primary=parity[index]; proposed_secondary=xors([p2,old_primary,active])
          parity[index]=active;p2=proposed_secondary
          assert xors(parity)==p2
          for lost_primary in range(len(parity)):
            recovered=xors([p2]+[x for i,x in enumerate(parity) if i!=lost_primary])
            assert recovered==parity[lost_primary]
            # Additional one missing data page in the affected group.
            current=states[lost_primary]
            lost=0;got=xors([recovered]+current[1:]);assert got==current[lost]
            host_parity_cases+=1
        restored=b''.join(x for group in states for x in group)[:len(new)]
        assert restored==new and sha(newhdr+restored)==pins[seed,5]['sha256']
        rows.append(dict(seed=seed,page=page,width=width,body=len(new),groups=len(a),data_pages=sum(map(len,a)),primary_bytes=len(a)*page,secondary_bytes=page,undo_bytes=page,active_scratch_parity_bytes=2*page,exact_cuts=exact_cuts,data_loss_cases=missing_page,stale_parity_refused=stale,host_plus_data_loss=host_parity_cases,target_sha=sha(newhdr+restored)))
print(json.dumps(rows,indent=2,sort_keys=True))
