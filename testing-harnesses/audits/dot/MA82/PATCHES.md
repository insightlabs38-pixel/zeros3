# Patch manifest

Base source is closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b; target is zeros3.go. No new archive tags, dependencies or configuration.

- selected.patch is the byte-exact final tuned combination. It applies after MA80, MA81 (which includes the selected LR48 filter), and LR49 without source conflicts.
- decode.patch is the untuned output-only block decoder experiment; it benefits history copying but loses small allocation count without the later hint.
- build.patch isolates exact bulk-match comparison. analyze.patch isolates the shared frame analysis output. checksum.patch and buffer.patch isolate replay state and scratch.
- untuned.patch combines all but the linked unknown-length capacity hint. Use selected.patch for the qualified result; do not apply alternatives over it.

SHA-256:
0c5fd0e3201647b9d9d376207fafb6c005edd747b7897452c022021b3862f39d  patches/analyze.patch
53c7a644b7473812de5395d8a360cf28637a7b58e815a2d7001f13ca880058e7  patches/buffer.patch
592b94c3785ddda076a153ff60157d6f3b29ea679409fb30627404c8ec784d7d  patches/build.patch
199115db334d8a1b72c6628dc874bc4b5df3309148f833b63127a19422731ed6  patches/checksum.patch
65ba9fb44b2acd556ee39ba2701c426b8e6b934b264d443391c68075b750ce3a  patches/decode.patch
d29fd5d9e7a05cfc746a0cf7158e68cf56799d49350d5f8e94ac3e329e88ae66  patches/selected.patch
0d135bdbcaf678620a1a556a633abe6531f6eca0dc24da5cafb87d7674a8392a  patches/untuned.patch
