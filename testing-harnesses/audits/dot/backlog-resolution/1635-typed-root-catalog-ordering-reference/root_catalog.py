"""Reference transaction ordering for expected typed roots. No native format change."""
from dataclasses import dataclass
import hashlib,itertools
@dataclass(frozen=True)
class Root:
    kind:str;id:str;gen:int;digest:bytes
class Ledger:
    def __init__(self): self.stage={};self.files={};self.live={};self.tombstones=set()
    def prepare(self,k,b): self.stage[k]=b
    def commit(self,k):
        other=[x for x in itertools.chain(self.live,self.tombstones) if (x.kind,x.id,x.gen)==(k.kind,k.id,k.gen)]
        if other or hashlib.sha256(self.stage[k]).digest()!=k.digest:raise ValueError("root identity/proof")
        self.live[k]=k.digest
    def install(self,k):
        # Only a durable committed receipt makes a prepared generation visible.
        if k not in self.live or hashlib.sha256(self.stage[k]).digest()!=k.digest:raise ValueError("not committed")
        self.files[k]=self.stage.pop(k)
    def delete_commit(self,k):
        # Tombstone is authoritative before physical unlink; no accidental adoption.
        if k not in self.live:raise ValueError("not live")
        del self.live[k];self.tombstones.add(k)
    def unlink(self,k):
        if k not in self.tombstones:raise ValueError("no durable removal witness")
        self.stage.pop(k,None);self.files.pop(k,None)
    def recover(self):
        states={}
        for k,d in self.live.items():
            b=self.files.get(k)
            if b is not None and hashlib.sha256(b).digest()==d:states[k]="live";continue
            b=self.stage.get(k)
            if b is not None and hashlib.sha256(b).digest()==d:states[k]="install";continue
            states[k]="missing-committed"
        for k in self.tombstones:states[k]="removed"
        return states
def main():
    data=b"immutable root evidence";r=Root("tree","test-only",8,hashlib.sha256(data).digest())
    for cut in range(6):
        l=Ledger()
        ops=[lambda:l.prepare(r,data),lambda:l.commit(r),lambda:l.install(r),lambda:l.delete_commit(r),lambda:l.unlink(r)]
        for op in ops[:cut]:op()
        st=l.recover();expected=[None,None,"install","live","removed","removed"][cut]
        assert st.get(r)==expected
        print("root1635 commit-cut",cut,"state",expected)
    l=Ledger();l.prepare(r,data);l.commit(r);l.install(r);l.files.pop(r)
    assert l.recover()[r]=="missing-committed"
    l=Ledger();l.prepare(r,data);l.commit(r);l.install(r);l.files[r]=b"bad"
    assert l.recover()[r]=="missing-committed"
    l.delete_commit(r);assert l.recover()[r]=="removed"
    different=Root(r.kind,r.id,r.gen,hashlib.sha256(b"different").digest())
    l.prepare(different,b"different")
    try:l.commit(different)
    except ValueError:pass
    else:raise AssertionError("reused generation admitted")
    print("root1635 disappeared/corrupt committed vs intentional tombstone distinction and generation reuse refusal PASS")
    # Committed roots never disappear from visibility just because bytes are
    # absent: report invalid and require exact recovery or operator decision.
    # One durable authority is required; raw filesystem glob is only a hint.
if __name__=="__main__":main()
