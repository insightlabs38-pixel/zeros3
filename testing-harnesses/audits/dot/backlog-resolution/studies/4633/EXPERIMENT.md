# Native exact physical Btrfs directory
Direct DF235 patch, compare original two producer images with independent physical reference. Extracted normal tests pass: 19 metadata nodes, 7 additional exact DUP mirrors, 578 raw item bodies, 294,912 physical metadata bytes. No data decoding or default switch here. Native full owner qualification required.
