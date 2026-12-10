# LR423: narrow the clean root-charge guard after a failed margin gate

Go 1.27.0, pinned stock DF67/68 root parser, 640 retained decodes per sample, three samples for each shape. The candidate maintains a preregistered 15% margin above measured parsed live bytes. This is only a conservative check on selected heap shapes, not an RSS bound.

The original range through 1,024 references failed: candidate 57,720 B versus 51,025 B live (13.1% margin). The failure is [retained](raw/original-gate-rejected.log). Do not relax the threshold. Lower the clean candidate's upper guard to **512 references**. New native checks passed:

| One descriptor | Candidate B | Parsed live median B | Margin |
|---:|---:|---:|---:|
| 128 refs | 8,800 | 6,608 | 33.2% |
| 256 refs | 15,480 | 12,368 | 25.2% |
| 512 refs | 29,560 | 23,888 | 23.7% |

127, 513, 1,024 and 1,025 references and the four-descriptor control all used stock pricing after tightening. The four-byte difference from MA1129's 8,804 B is the example manifest ID length. MA1129 used 128-reference live roots so the revised upper guard does not change its measured effect. MA1130 now checks the narrower shape on actual signed roots and preserves the old route for every excluded shape.
