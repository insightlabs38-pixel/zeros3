# MA128 active: matched scan bytes and diagnostics

The four-way verifier candidate held the successful verification stream to the same I/O across the six pack fixtures, matched the stock diagnostic order for ordinary damaged local records, and restored four independent natural-byte packs with matching pack IDs. The tiny pack fell from 1,839,689 to 269,440 allocated B/op in five paired rounds. The 48-record raw pack was at 0.996× stock time in these final first-wave pairings. This is not a physical SSD measurement or the fast raw verifyPackExact path.

Most remaining tiny-pack allocation was a separate, fixed 256 KiB reader under scanPackLayout. The index alternative bounds only a newly allocated reader to the validated index extent (existing reused-reader calls are unchanged). It is under independent test and paired qualification. A capped borrowing alternative retains the older copy path for large payloads as a diagnostic control.
