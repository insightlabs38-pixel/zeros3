# DF193 held-out plan (written before any of it was fetched)

Engine frozen at the commit that adds this file. Families: set `hold` of collections.tsv, none of them looked at before; the detector and every number in the codec come from set `dev`.
rollup is Rust (ELF, PE, Mach-O), lefthook Go, grpcio C++, lxml C, pydantic-core Rust for AArch64. Controls: three other instruction sets, WebAssembly, JavaScript, fonts.

Runs: `ab.sh` (DF168's lab: one served store a family, optimizer on, a release a week, then 25 quiet days on a moved clock), all releases kept, two interleaved runs an arm, pin 6979dffe against
the frozen engine; both runs of the pin give the spread. Every object is read back and compared, then `verify -deep`. Records: `lab_test.go.txt` on every chunk of the native families.

Expected:
1. Store at the end: x86-64 families (grpcio, lxml) at least 10% smaller, the AArch64 one at least 6%, mixed ones (rollup, lefthook) at least 8%.
2. Controls within 0.5%, CPU within the spread, and no code record in three, lora, wasm.
3. Maintenance CPU of native families at most +20%, bytes written no more than the pin's +2%.
4. CPU of reading every object whole at most 3 times the pin's.
5. Records of code: x86-64 at most 0.87, AArch64 at most 0.93 of the pin's best coding of the same chunks.
