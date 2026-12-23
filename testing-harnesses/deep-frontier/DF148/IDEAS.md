# Ideas beyond DF148
1. **Object chunks inside an image.** Files above 16 KiB could share with objects if an import also ran the object chunker from each file's first block
   and looked the chunks up. It costs a second hash of the image (about its import CPU again) and one repeated 4 KiB block per cut, so it only pays
   when the store is known to hold the files.
2. **Volumes from a tree of objects.** With rows over object chunks, a file system image could be written that maps the files of a prefix and stores
   only its own metadata. It needs a file system writer, not a parser.
3. **Partial reads of extents.** A per-block digest list beside a chunk would let a random 4 KiB read verify 4 KiB. It is 8 bytes per block if truncated
   digests are enough to detect damage, with the full digest still checked by scrubbing.
