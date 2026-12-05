# ZeroS3 Dot research state

- MA40 measured and qualified bounded Zstd frame, proof, and replay memory in the 2,236-line systematic region following MA39. Evidence and tested standalone source diff are in MA40.
- Baseline: closed DF38 7a97e801e273c9a56317590a25b14cfd5549bb70, plus LR28's proven core where noted. Read-only upstream c6b7a479cd5d992de1e0ff94cf6d7215559d9262 was still DF39 active with root qualification running.
- LR28 f3623739c3fbee199a7746bdf7d7ea1e6e586e8b improved fixed CPU. MA40 reduces allocation on top of that baseline, independently identifies the remaining small modeled range startup cost, and preserves exact output. Other branches and engine source on audit/dot remain untouched.
- Next: LR29 full-text work and native investigation of exact restart/range economics (MA40/NEXT.md). Future systematic scan resumes at DF38 line 74643 around repZSappendUv and skeleton serialization; relocate on the latest closed source.
