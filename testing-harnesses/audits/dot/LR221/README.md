# LR221: the native paired baseline reverses the translation result only with a compatible producer

Use the same compact-directory preview and fsynced native packs as LR220, but charge both related archive versions for all three alternatives. Two genuine tracked archives supply the underlying bytes. The new example version has three deterministic edits, so this is a controlled paired-history test, not a claim about independently published releases. Test using the original archive as basis and using the same Go gzip level and flush schedule for both versions. The baseline stores both compressed versions using the ordinary CDC chunker and pack compressor. Every preview and old recipe passed whole and 20 4 KiB exact reads against its verified pack.

| Real archive input / basis | Old translation allocation | Compact allocation | Paired CDC allocation |
|---|---:|---:|---:|
| DF20 logs / original compressor | 303,104 B | 303,104 B | 294,912 B |
| DF20 logs / matched compressor | 172,032 B | 167,936 B | 315,392 B |
| DF21 lane artifacts / original compressor | 610,304 B | 606,208 B | 585,728 B |
| DF21 lane artifacts / matched compressor | 348,160 B | 339,968 B | 557,056 B |

The originally compressed bases selected no translated frame. Matching production settings selected 17 and 50 frames respectively, and the native translation representation already won; the smaller recipe contributed another 4 KiB and 8 KiB of allocated savings. Producer compatibility matters more than directory density. No default or format change. Screen naturally related releases before adding a new recipe mode, and keep the paired native CDC pack, actual read work and old-reader refusal as gates.

Reproduce on selected MA429 using the MA428/214/220 helpers and both tracked archives identified by digest in evidence/native.log. Run go test -run '^TestLR221ArchivePairedPhysicalRecipe$' -v on a filesystem with st_blocks.
