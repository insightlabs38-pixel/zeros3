# MA3658: qualify prior retained-version point projection on current owner

Transfer existing MA3116/MA3108 (DF94), not a novel improvement.
Compare selective persisted row decoding and mutable/frozen history
resolution against current DF104/105. Keep both public consumers
(restore and signed historic replication) and entire row validation.
On parser anomaly return the original decoder's row/error, including
legacy timestamp diagnostics. Capture 8, 64, 512, and 2,048 actually
persisted versions, exact output and restoration, overlay precedence,
legacy encodings and error messages, race and both Linux builds.
Native pair pricing is separate from the clean result.
