# Beyond DF193, ranked by expected effect and evidence

1. **Deltas between instructions, not bytes.** Versions of native files keep a third of a settled store in delta programs (grpcio 3.2 of 9.4 MB, lxml 1.8 of 5.1). Their literals are too short to hold instructions
   (code records take 0.1-0.8% off them). DF109 showed the alternative for Go files: normalize both versions, then match. The split here needs no container and no function table, but a
   version would have to be matched in split form, and a range read needs a way from file offsets to columns.
2. **Pages of code in constructed references.** Reference pages of native stores hold machine code (3 MB on lefthook at the pin) in static blocks. The page formats are DF194's now; a code page is a code record of a page.
3. **More instruction sets.** The detector and the opcode tables are the only parts that know one. i386 needs the x86 tables without REX and another sign for it; RISC-V and Thumb mix two lengths, 32-bit ARM fits the lane
   form with its own branch. WebAssembly has explicit types and LEB operands: a parser of its own. The other instruction sets of esbuild stay at 0.37 of their size.
