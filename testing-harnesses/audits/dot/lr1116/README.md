# LR1116: partial loss overlap and output proof are separate gates

An eight-data-member XOR stripe provides one independent equation per
offset. Disjoint lost intervals in different members are reconstructible;
two lost inputs at the same offset are not, even if their physical
offset ranges also look disjoint at the pack-file level. The model
checks crossing a member endpoint, disjoint and colliding coordinates,
and demand wholly outside a collision. Partial success cannot answer
an authenticated unit if any required output byte remains unknown.

Inference from [LESS](https://www.usenix.org/system/files/fast26-cheng.pdf)
and [DRBoost](https://www.usenix.org/system/files/fast26-niu.pdf):
repair placement needs a measured coverage distribution and seek
cost, and the reconstructed unit must match the assurance contract.
For an existing raw ZeroS3 read index, verify the entire raw proof
block after slicing helpers. For a compressed frame the proof is over
logical bytes: fetch its encoded slices, retain dictionary verification,
decode and compare before return. No proof is borrowed from an adjacent
frame; no partial repair is written back. MA4570 is the narrower native
one-member, raw proof qualification, not evidence for these broader
cases or independent failure domains.
