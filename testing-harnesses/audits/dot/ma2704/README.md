# MA2704: qualify cold-build and small-leaf projection changes together

Apply `cold-and-small-leaf-projection-add-on.patch` on the exact MA2695
engine `4e6eadca4ee26da3bcfb4db32ded0bfef61ebbe4`. Result:
`d4349155bb53c0376f8a1c109b540c1996176b9a`. This reuses the MA2696
temporary-allocation and small multiset changes without changing the
signed proof protocol, sort order, multiplicity or on-disk format.

Source stamp and map regenerated, producer closure checksums unchanged.
The separate dense and actual older binaries exercise peer compatibility.
The cold-construction and mismatch timing claims are from the individual
batches, not claimed for the combined variant.

Seven focused and seven race checks passed; both Linux builds passed.
