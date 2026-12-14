# MA3052 · Reuse a dictionary-seeded writer across same-dictionary trials

The two candidate programs for one dictionary differ, but use identical
initial DEFLATE state. Reinitialize the same writer via Reset instead of
constructing a second one, strictly within that dictionary. Verify the
Reset result against NewWriterDict for each stream, check actual framed
envelopes and copy layouts, and count reuse in matched and forced-literal
release fixtures. No default-mode claim for a lane that does not use
dictionaries. No reuse across distinct dictionaries or borrowed output.
