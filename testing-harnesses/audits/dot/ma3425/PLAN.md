# MA3425: avoid a second open on a locally unsealed segment
Before running full sealed-pack proof, use only the existing local
descriptor and initial size to reject a file whose footer magic
cannot exist at that boundary. A plausible footer, failed read or
registered remote body still runs the existing full proof. Every
record in the active prefix is still checked. Price ordinary native
segment opens and use valid/torn/footer-collision fixtures in both
formats and live sealing/concurrent recovery controls. No change if
seal races or signed visibility diverge.
