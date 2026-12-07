# MA389: Retire a shared descriptor only after its last native reader

MA388 used immutable files known for the whole experiment. A native prototype now scopes sharing to an installed pack generation. Acquire the generation once per reader, replace it under a short holder lock, and keep the previous file handles alive while their leases remain. A second replacement is refused while one retired generation is still borrowed. Capture of the lease, not a cached reading of the active pointer, is the basis for retaining descriptor lifetime.

Two real readers retain the old pack over a generation swap and still verify exact bytes. A new reader sees the new pack. The final old lease (not the first) closes original descriptors, a subsequent replacement proceeds, and concurrent readers complete 4,096 positional full proofs. Five normal and three race repetitions passed. This controls installed generations, not all descriptors across process startup plus externally staged candidates. No source artifact is retired, no filesystem-visible catalog is changed and no production code is enabled.

Apply MA388's scoped reader ablation to MA382 and run go test -v -run '^TestMA389RawDescriptorRetirement$' zeros3.go ma389_pack_descriptor_lease_test.go.
