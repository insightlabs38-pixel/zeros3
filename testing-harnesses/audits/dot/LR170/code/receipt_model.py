"""Exhaustively compare native proof semantics with scoped provenance receipts.

A trusted producer marked a record only after observing the exact encoder
profile output for the same input digest and immutable pack body ID. Boolean
model does not create authentication and never authorizes persistent receipts.
"""
from itertools import product
from statistics import median

n = 4
bits = tuple(product((False, True), repeat=n))
trials = stale_naive = unsafe_trusted = total_naive_save = total_guarded_save = verified = 0

for actual, claimed, pack_ok, profile_ok, mark_trusted, input_ok in product(bits, bits, (0,1),(0,1),(0,1),(0,1)):
    # Trusted matching certificate cannot claim canonical bytes for noncanonical
    # actual records; absence/incompleteness is allowed. Other certificates
    # may describe old pack bytes or another encoder and are not evidence.
    bound = bool(pack_ok and profile_ok and mark_trusted and input_ok)
    if bound and any(q and not a for q,a in zip(claimed,actual)):
        continue
    trials += 1
    def admit(mode):
        nenc=0
        for a,c in zip(actual,claimed):
            if c and (mode=="naive" or mode=="bound" and bound):
                continue
            nenc+=1
            if not a:
                return False,nenc
        return True,nenc
    stock,cost=admit("stock")
    naive,nc=admit("naive")
    guarded,gc=admit("bound")
    stale_naive += naive and not stock
    unsafe_trusted += guarded and not stock
    assert guarded==stock
    total_naive_save+=cost-nc
    total_guarded_save+=cost-gc
    verified += stock

print(trials, verified, "bad_naive",stale_naive, "bad_guarded",unsafe_trusted,
      "naive_encode_steps_reduced",total_naive_save,"bound_encode_steps_reduced",total_guarded_save)

# Byte accounting includes a pack ID, producer/profile ID and one bit per row,
# not a guessed signature/barrier overhead. Report byte floor and discard
# for packs ever lacking the frozen exact producer binding.
for rows in (32,256,1024,65536):
    for size in (96,1024,65536):
        b=32+32+(rows+7)//8
        print("overhead-floor",rows,size,b,b/(rows*size))
