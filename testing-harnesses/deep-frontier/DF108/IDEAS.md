# DF108 future ideas

* **Logical Git entry reuse.** Packs of the same objects with different parameters share no stored bytes
  (d-packparam: all-rep 52.7 MB vs 47.1 MB delta). Storing a full entry's plaintext with an exact DEFLATE replay
  (the decoder already reads `repGTModeP`) would share content across zlib levels; delta entries would also need
  their base choice and instruction stream as a residual. Worth it only for stores that hold repacked generations.
* **Shared per-version layout metadata.** A Git representation repeats an object index and entry table per version
  (~1 MB per 11k-object pack). Sorted-run or prefix-shared index sections across generations would make metadata
  track changed entries; needs a new index section form and a fence.
* **Coarser exact components for tar/Git.** One record per 512 B header or small entry costs 96 B of framing and one
  fetch per whole read (whole reads 10-100x CDC). A slice member (component, offset, length) would let headers of a
  version share one compressed component; a wire format change, justified only if structural kinds start winning.
