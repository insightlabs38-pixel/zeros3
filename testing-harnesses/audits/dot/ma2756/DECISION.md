# Native one-buffer seal encoding

MA2751 holds 600 exact byte encodings. Exercise the same helper
inside real authority-group file creation and sealing, holding the
existing read lock over the same validated index and seal offset.
Compare exact final wire files and metadata reopen on both MA2744
shapes plus a many-small-frame case. Test focus is actual group
append/writes, not only encoder timing. No on-disk format change,
no skipping file validation, no modification to protected branches.
