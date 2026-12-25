# Native two-pass compact DEX exact mask staging

**Accepted independent DF147 patch**, Dot I-105/MA103 successor to held257. Owner 1fc9e1f78ea8fee80fd1e4dcdf62f056dd8012de source de6605d6d733d87d1abbf3f839be305e9b36b86d. Exact replay ac86001f36ea012fc8e66a4982d51e1e2242f781.

Retain both original native source walks, exact patch count, every generic read and validation, and all standard replay behavior. For at least 65,536 slots and a representable source size only, stage an exact 32-bit offset and palette ordinal instead of a wide patch descriptor. The palette is checked against the actual native generated mask bytes at every slot. If a value is outside the compact domain, reconstruct the already collected prefix exactly and continue the same source pass in the existing wide form. The generic wide reader and small DEX/other managed formats remain on the existing path. No new wire format, checksums, parser assumptions or source-observation shortcut.

Independent two-pass reference tests four genuine DEX inputs and compares metadata, every ordered patch+mask byte and actual native offset coder. Compared to stock count-and-fill, fixed compact stage Calendar17.23→11.49MB, Loop29.99→22.32MB allocations; median wall59.99→55.77ms and113.06→102.76ms. One-pass growth remains rejected (257). Final actual native complete encoder is compared against exact source-owner encoder in the same binary, two rotated pairs per source, every component byte, metadata/cuts/sections/stats, exact ordered ReadAt request digest and count, and ordinary native complete decode back to original file. Final actual focused race covers compact Calendar and wide KISS secondary plus independent concurrent encoders; producer identity and replay pass.

| Four actual files | Native full encoder stock / compact median ms | Allocated bytes stock / compact |
|---|---:|---:|
| Calendar |357.29 / 328.36|131073504 / 125330984|
| KISS main |100.00 / 92.99|36347864 / 34873432|
| KISS secondary (wide fallback) |28.14 / 22.73|9082028 / 9079312|
| Loop |706.13 / 763.52|215926736 / 208259048|

The compact stage halves descriptor backing and the full encoder saves 5.74/1.47/7.67MB on selected sources. Full CPU is improved on Calendar and KISS, Loop is noisy/mixed; do not claim universal throughput gain. Exact source calls unchanged (231,174/79,242/19,194/475,852). No claim of a new storage format or cumulative integration.

Go 1.27; exact DF147 owner+native.patch and pinned sources (ZEROS3_DEX77_CORPUS). Native TestBacklogDEX259Native and TestDF45ProducerIdentity normal; focused race Calendar/KISS secondary with ZEROS3_BACKLOG_259_CONCURRENT=1. The 257/259 reference-only tests can be compiled separately for comparison.


## Independent native patch

```diff
--- a/zeros3.go
+++ b/zeros3.go
@@ -164,7 +164,7 @@
 //   164981    Pack protection sets: Reed-Solomon columns, domains, repair (`zeros3 protect`, DF141)
 //   167202    Sparse volumes: typed generation roots, map tree, overlay runs, volume bundles (DF140)
 //   170868    CLI dispatch, HTTP server/startup, and main
-//   191554    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
+//   191676    Declared sources: recipes, public generators, create and adopt, kind 20 (DF133)
 // =============================================================================
 
 // =============================================================================
@@ -135530,7 +135530,7 @@
 // from. Do not edit by hand.
 //
 // BEGIN rgProducerSource
-const rgProducerSource = "3ee5712825b8d61e630cb94645ebc09d6cef3566e8b11da6d6c320196553f8dd"
+const rgProducerSource = "4ab9e614635781516a9803757bdb29ebf50f69f3303fec754c4a4f1e6cecaf3c"
 
 // END rgProducerSource
 
@@ -183445,6 +183445,8 @@
 	r       io.ReaderAt
 	spans   []repIXviewSpan
 	patches []repIXPatch
+	compact []repDXPackedMask
+	palette []repDXMaskPattern
 	size    int64
 }
 
@@ -183511,17 +183513,32 @@
 		if got != len(dst) {
 			return n + got, io.ErrUnexpectedEOF
 		}
-		j := sort.Search(len(v.patches), func(j int) bool { return v.patches[j].Off+int64(v.patches[j].Len) > file })
-		for ; j < len(v.patches) && v.patches[j].Off < file+take; j++ {
-			p := &v.patches[j]
-			a, z := p.Off, p.Off+int64(p.Len)
-			if a < file {
-				a = file
-			}
-			if z > file+take {
-				z = file + take
+		if v.compact == nil {
+			j := sort.Search(len(v.patches), func(j int) bool { return v.patches[j].Off+int64(v.patches[j].Len) > file })
+			for ; j < len(v.patches) && v.patches[j].Off < file+take; j++ {
+				p := &v.patches[j]
+				a, z := p.Off, p.Off+int64(p.Len)
+				if a < file {
+					a = file
+				}
+				if z > file+take {
+					z = file + take
+				}
+				copy(dst[a-file:z-file], p.Bytes[a-p.Off:z-p.Off])
+			}
+		} else {
+			j := sort.Search(len(v.compact), func(j int) bool { return int64(v.compact[j].off)+int64(v.palette[v.compact[j].code].n) > file })
+			for ; j < len(v.compact) && int64(v.compact[j].off) < file+take; j++ {
+				p := repDXUnpackMask(v.compact[j], v.palette)
+				a, z := p.Off, p.Off+int64(p.Len)
+				if a < file {
+					a = file
+				}
+				if z > file+take {
+					z = file + take
+				}
+				copy(dst[a-file:z-file], p.Bytes[a-p.Off:z-p.Off])
 			}
-			copy(dst[a-file:z-file], p.Bytes[a-p.Off:z-p.Off])
 		}
 		n += int(take)
 		off += take
@@ -183532,6 +183549,83 @@
 	return n, nil
 }
 
+// A DEX field is at a 32-bit file offset. The byte pattern is exact, not a predictor.
+type repDXMaskPattern struct {
+	b [5]byte
+	n uint8
+}
+type repDXPackedMask struct {
+	off  uint32
+	code uint8
+}
+
+func repDXUnpackMask(p repDXPackedMask, palette []repDXMaskPattern) repIXPatch {
+	x := palette[p.code]
+	return repIXPatch{Off: int64(p.off), Bytes: x.b, Len: x.n}
+}
+func repDXFixedMaskPalette() []repDXMaskPattern {
+	p := make([]repDXMaskPattern, 20)
+	for n := 1; n <= 5; n++ {
+		for k := 0; k < 4; k++ {
+			var b [5]byte
+			if k >= 2 {
+				for i := 0; i < n-1; i++ {
+					b[i] = 0x80
+				}
+			}
+			if k&1 != 0 {
+				b[0] |= 1
+			}
+			p[(n-1)*4+k] = repDXMaskPattern{b, uint8(n)}
+		}
+	}
+	return p
+}
+func repDXMaskCode(p []repDXMaskPattern, b [5]byte, n uint8) (uint8, bool) {
+	if n == 0 || n > 5 {
+		return 0, false
+	}
+	var k uint8
+	switch b[0] {
+	case 0:
+		k = 0
+	case 1:
+		k = 1
+	case 0x80:
+		k = 2
+	case 0x81:
+		k = 3
+	default:
+		return 0, false
+	}
+	code := 4*(n-1) + k
+	return code, p[code] == (repDXMaskPattern{b, n})
+}
+
+func repDXCompactWindowView(r io.ReaderAt, size int64, excised []repIXSpan, patches []repDXPackedMask, palette []repDXMaskPattern) (*repIXWindowView, error) {
+	if len(patches) > 4<<20 {
+		return nil, repIXbad("masked view limits")
+	}
+	v, err := repIXNewWindowView(r, size, excised, nil)
+	if err != nil {
+		return nil, err
+	}
+	v.compact, v.palette = patches, palette
+	sort.SliceStable(v.compact, func(i, j int) bool { return v.compact[i].off < v.compact[j].off })
+	end := int64(0)
+	for _, packed := range v.compact {
+		if int(packed.code) >= len(palette) {
+			return nil, repIXbad("mask geometry")
+		}
+		p := repDXUnpackMask(packed, palette)
+		if p.Len == 0 || p.Len > 5 || p.Off < end || p.Off > size || int64(p.Len) > size-p.Off {
+			return nil, repIXbad("mask geometry")
+		}
+		end = p.Off + int64(p.Len)
+	}
+	return v, nil
+}
+
 // Port source: zeros3-z3/idxref/window.go
 // FNVRange hashes a range in bounded windows, identical to FNV64 over its bytes.
 func repIXFNVRange(r io.ReaderAt, start, end int64, scratch []byte) (uint64, error) {
@@ -184959,26 +185053,54 @@
 	}
 	// masked payload and per-slot reference bytes
 	mOff, mLen := f.mapSpan()
-	patches := make([]repIXPatch, slotCount)
+	var patches []repIXPatch
+	var compact []repDXPackedMask
+	var palette []repDXMaskPattern
+	if slotCount >= 65536 && f.Size >= 0 && uint64(f.Size) <= math.MaxUint32 {
+		compact = make([]repDXPackedMask, slotCount)
+		palette = repDXFixedMaskPalette()
+	} else {
+		patches = make([]repIXPatch, slotCount)
+	}
 	patchIndex := 0
 	if _, err := repDXwalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(s repDXSlot) error {
-		if patchIndex >= len(patches) {
+		if patchIndex >= slotCount {
 			return repDXbad("source changed during analysis")
 		}
 		var b [5]byte
 		local := s
 		local.Off = 0
 		repDXMaskSlot(b[:s.Len], &local)
+		if compact != nil {
+			code, ok := repDXMaskCode(palette, b, s.Len)
+			if ok && s.Off >= 0 && uint64(s.Off) <= math.MaxUint32 {
+				compact[patchIndex] = repDXPackedMask{uint32(s.Off), code}
+				patchIndex++
+				return nil
+			}
+			// Preserve the exact prefix and continue this same observed pass in the wide form.
+			patches = make([]repIXPatch, slotCount)
+			for i := 0; i < patchIndex; i++ {
+				patches[i] = repDXUnpackMask(compact[i], palette)
+			}
+			compact, palette = nil, nil
+		}
 		patches[patchIndex] = repIXPatch{Off: s.Off, Len: s.Len, Bytes: b}
 		patchIndex++
 		return nil
 	}, false); err != nil {
 		return nil, err
 	}
-	if patchIndex != len(patches) {
+	if patchIndex != slotCount {
 		return nil, repDXbad("source changed during analysis")
 	}
-	masked, err := repIXNewWindowView(r, f.Size, nil, patches)
+	view := func(excised []repIXSpan) (*repIXWindowView, error) {
+		if compact != nil {
+			return repDXCompactWindowView(r, f.Size, excised, compact, palette)
+		}
+		return repIXNewWindowView(r, f.Size, excised, patches)
+	}
+	masked, err := view(nil)
 	if err != nil {
 		return nil, err
 	}
@@ -184992,7 +185114,7 @@
 	if cfg.Observe != nil {
 		cfg.Observe("offsets")
 	}
-	payload, err := repIXNewWindowView(r, f.Size, []repIXSpan{{Off: 0, Len: repDXHeaderSize}, {Off: mOff, Len: mLen}}, patches)
+	payload, err := view([]repIXSpan{{Off: 0, Len: repDXHeaderSize}, {Off: mOff, Len: mLen}})
 	if err != nil {
 		return nil, err
 	}
```


## Complete independent evidence

The ZIP below contains the exact original per-study files, including source/tests, native or reference patch if present, and raw measurements. Decode the base64 block, verify SHA-256 4e22c976b1a1828e48322efcb88445e678dc79d56c735bce42ff5e1c9556288b, then unzip. Use the recorded exact owner pin; this is not consolidated code.

```base64
UEsDBBQAAAAIAK97mV3SsepCuQUAAKUKAAAJAAAAUkVBRE1FLm1kXVbLcts2FN37KzDTTeJIFB/i
q54ubMfJeJLYGduZ6XSTgQhQQk0SLAHacUfrfkA/sV/ScwFSjr2II5EX93EeF/qFXXGrHiSzj3rZ
c2NYpdueV5a9v/idyR/0qeXmnhnLt6rbHh0dH59WleytFEx1QvYSfzqEf4jWOeu5rXbHxwv2Xlt2
uYzCdPXlNAoTZkYcMkYPzGq2k42I0zxg14+dHFhUV6WM6ryQvKilLMJaRHItKlFncR2mmRBFGMVC
MqPHoZJMyCwLU5GJPElEkYuIbzZ1UhdJuZFJmMpyk2SbIhMBu3D9D7Jv+BPjVZGFYVQnmeTIV1cF
8vB1WcQijWQk43gdo4koODq6kZarjm203TE9KAzOG9Z5oKYmHnlzbxYTQm5sIDd2Fo8e5PDEthKj
qQrFuWC8E+yBN0oghe4W7jtvGgK1E3wQc4sbueMPSg8B+wCkuGWN5MayLF2kScZMo63xZ+nAIA2A
55vm0JNRf0umu+Zp4eiSiJ0aTOLlRlmm69pI61L0vJHWInwQbjrVGUut6hrZHxXQ9kMJaapB9Zaa
utvJwzkFpexkdQ8Z8C2n08ziNYqNz1g5EDhJxWlo82SlobE8RDRPwC6pIMAZXU49WkPFKdesRKFb
FFhg5kqjzjBWU62GwH1CXNPIiqoAk1r98DM3T25OHLGqG31Gw9sDWE7sIJmeyx/KIGrrB6/10Pph
ZxLdYyoGtVJS0xJ7cMgKCsGzlneAW7iTHBwNkjoGFS+zA9FdwK406+Qjcg5yOrDwUJqxhaJ6Phgq
Y/C1J7kAlGFqeqk3ePfgVMTMTg+2Gi30evmTEQ9GBhZykB1GBepoqkYKmmhUnXTuVl0/ToJyUENQ
rIXyoVI+yxjyQBLhxfDuwKJX4QuuJ21VGgcCdu4TCrK7sbq69+5Y4tyyVk2zYCBKigPHXq/nEBcZ
IsqDOPnvn3+jKFiXX84W7LPWfVwGZYmHcRwk8ZczMpCuHBTmBH0LBbXDlU06xaVpkOetmy+KkiDM
KGEYB3nWGqyeTnqYtoN+hM09ZYTan15Lb7Ch3sKIzh0vR6Wm4QIw27lxnRnmgWc3eOPNvLlFdwjv
ntW4Qf4BhgVtbNDWmaXnajCslzPtMxlUQ3dEMnGwOJC1ggrMyqBvAmMFLO1hNc0E3kC9p7QL/xqh
BibUlv7z3Lu1RR/9MkCl14MKSZ2zDQeRYPSwE0GlfIVRravRoODAK0qAxp/vlJlfV8yZ6tPl7S0z
ZGxBdftmNC+uFbyoxmGgjxN6ILsftBgrApJilPVOn3YokQpL7LFCofe5KfRp2H6+7OoR9p3Z8PJc
HZqcpNRS/KnXGMbxu+t17P5ov1wu6d+v/g/qHobcJ7jj4hLhSVwESbaPkijMkzRc41EUp0kSlsWa
jjgU3MrYR2EYhCECyhgy3idZss6LjE4k6yJP1kl8OPAM2xu/tyB+Yugt26NeRGfglTzZl2ERh3FB
ScO8TCKXgizF9nmYBVGCN3mWBGm8j6O0jLMctw0O41hahutif3R099M+9l7d8eYBiDzfD04dtOaI
DNL3S5Q5RcOS6xVMna/yIMthYtpjctreXuzw5gc6eP71G/lKtWD7AW8R+UI+BIFfDBTWaWWeVi3t
lBNcGPgO7TRctWzsFGkQIrC7QY/bHZYeI4/OPw+m+6ACegbR1Y53W+f/JFpEaDcvF/hlsIrKRVSu
V+s8XRRp/NbtcV/BXZm00qGOgaDxW53WdjW2Y+M1pzort4PbV5DnR82iIM5PJpf6X09uS7zz3gv8
9euuatV1z/CwN39c3FzfJt+xwvP8+/n1zddvt9SOL3MHW5+BiEZvEQD+pueUiN69/7BOv07+uZzt
01HDzclL785or16J7VFhXU49nJ2ef/p8/fE76qCTq/NvNzcXV3e/Rf76xAZd4c3zTbSkHyfTdVTB
YxsvKpgT40nsT1gNATUh5/apMoTW/1BLAwQUAAAACACve5ldEs1KfgQAAAACAAAACgAAAGJ1aWxk
LmV4aXQz4AIAUEsDBBQAAAAIAK97mV0AAAAAAgAAAAAAAAAJAAAAYnVpbGQudHh0AwBQSwMEFAAA
AAgAr3uZXRZHhgfbAAAAhQEAAA8AAABmaXh0dXJlcy5zaGEyNTZ9kElqQ0EMRPc5hS/gRFMPOk5r
ghATG38COb6b7OxFdgUq6pWqz9UHUQPQGh6KLqZd2NaWQBCYJNm0Ac5G7jOURmS6tiVUcTpF/o5x
9uv99nN8+Lrkd6z72S/rOPJ439e3plWafRlMlCAujIRouixXNJ7efDKWdIkuueuojeWTCrahTF4Y
X5/H8ZQ/ffFcoANNZ4oUEXsNyEEGnj07QvG04hTN0WlXb0KhLUg88J98+gMwgKmVL+GuGFFZzOYQ
TlhzY1FmIaI2Y0DgPVsNtupmRA78Arhcr7enBx5QSwMEFAAAAAgAr3uZXRLNSn4EAAAAAgAAABQA
AABpZGVudGl0eS11cGRhdGUuZXhpdDPgAgBQSwMEFAAAAAgAr3uZXQ7AHnArAwAAYCAAABMAAABp
ZGVudGl0eS11cGRhdGUudHh07Vrfb9owEH7nr7jHINEMsBOSsD50pd1PdVWhm7RqqhzHYREhRonR
Siv+950DtKGFrbC2Utu8JNH57ruzc/4uZ9jd3YWT0yMA6IlMdQ6pdZzKYMxF+jEQiYrUpIJjcClS
mZFzn/FBLPvn0XzsXKGR2ZdegzoefPKAtAgEgscsZSqSSVaDIOqjDtg2CULfsQkLfZfWrRqIjLOR
yODs5/09nHjg2KsdWNTxG8QlolEPqSP87Rx89oAS2ljtogAZJUqkIePi6l0s+aAbXQqjCihtw4nI
hDKqbSgKu+Oh4WMk/kSJ6vzehkia39MIkaZmbgUPDosKBdCOYEEcJdrcCObPoKKhMHt4qYEcgC9l
jE46Mtd6u8N/sQQylY65upq24SBNUSzSVKZt+MbisTAGYgIsmVT1ZWpqw6f1iApP6zCXFVweaFU0
QYgo6ecByWJIxzGLEmN0/Zrm0KdJpIxI62GCMcWWx6emHi+gnOBkCiBGMrNE5ZlBVecQC25Z7KGL
AM5IMzerwQIAFyIMta5NEWuBhCjz/CoYzcZtWlvys6eewpPWuOvnvtDV2dhmMGvWdWm+etvde9Pl
0n+8uVynYMNjmQm92RNxoXQqLyJdGOQKmxho+QY8eOghoVJa8mDJgw/Gg+/ZKDO4ugAuUXahzP3Z
/U62tuFjEkpD5eSo41cwRAo1E340HnKZik5vMkLtbL6tNWNwGWeL55u56Z3bE0mGca1wXAM1599r
AsAcxwS/xcQ68JcwDx3NS5jHDUpZZcsq+4yr7IEHDbe5usg6rZbVqrcsl4aEELplP/MVG6bGmpaM
1akQbj2wXNtvCBKuLOtPXri2S5sNlqT7l0Vnvt0KORUusywrdLfsUo+wiaS2W348lR9PZRNZlrdX
W94+eNBaw4Ku03QDp8ntsB4IslR7NnDwpTytK4m2JNqSaF850e57QIi1po/AL/zQalLOWdhwmL0d
0x4jlTu07CMKS/LDA4s0N6g9r4DPyyO+8ojv8Y74/rsSPEty7zzqIVHL9SDtL37zx1qYwZuiQI5T
LiAVv3FZlEgqOzs7cLzX7Xpr/y8AhmPWaVataLXKH1BLAwQUAAAACACve5ldEs1KfgQAAAACAAAA
GwAAAG5hcnJvdy1pZGVudGl0eS11cGRhdGUuZXhpdDPgAgBQSwMEFAAAAAgAr3uZXTN8U2YnAwAA
YCAAABoAAABuYXJyb3ctaWRlbnRpdHktdXBkYXRlLnR4dO1aUU/bMBB+51fcYyq1WVM7aZKOB0Zh
Y5sYorBJQxNyHKeLmsZV4moU1P++c9pCgLLRDpiAvCTR+e67O+f8nZ12c3MTDo/3AeBI5Kq7S+2D
TIZjLrK9UKQqVpMNHINzkcmcnAaMDxLZP43nY6cKjcy+9C3q+nDog+tAKHjCMqZimeZ1COM+qoBN
3cAiHhFWM6KuCOogcs5GIoeTH/d38MGHtrfcgee2vNBtcSdqhoKQaD0Hn32ghFrLXZQg41SJLGJc
XLxLJB/04nNh1AClHTgUuVBGrQNlYW88NAKMJJgoUZvfOxBL81sWI9LULKzgwWFRoQTaFSxM4lSb
G+H8GVQ8FOYRXuogBxBImaCTriy03jb4T5ZCrrIxVxfTDuxkGYpFlsmsA19ZMhbGQEyApZOavkxN
bfi0HlHhaR0WspLLHa2KJggRp/0iIFkO6SBhcWqMLl/THPo4jZURaz0sMKbY9fGpqcdLKIeYTAnE
SGeWqDwzqOkaYuENiy10EcIJaRVmdVgA4EREkdZ1KGItkBBlXl8lo9m4Q+vX/Gypp/CkNW77uS90
bTa2Gswd83otX73s7r3oCulf3lyhU7LhicyFXuypOFO6lBeRLgwKhVUMtHwFHuz5YHmt5TTIAqcd
cSo8Ztt25NnrMe0BUrlL7/DQpEJ4zdD2nMAS17j8P1LLemWzwpRs+0CIvXxKXJyOyG5RzllkucxZ
b9K7f3itbrttt5tt26MRIYSu2aE/Yg5tstyD45AwClyHsCjwaHPNwvlUteiqRVctumrRr7xF7/p4
qKK04sGKBx+MB9+zUW5wdQZcouxMmduz+61q7cBeGklDFeSo41cwRAo1U74/HnKZie7RZITa+XxZ
a8bgMskXz1e56ZV7JNIc41riuA5qzr+XBIA1jgV+g4l14C8hDx3NS8jjCqXqslWXfcZd9osPrkWq
Y2ppSr7jxoO0Vth3vIJeXjXOqnE+XuP8Z55+ltS78+gfq/Z9oNTxqiNUdYSqPiVVm9xXucltez5k
/cVv/phMDm/KAjnOuIBM/MKglUg3Go0GHGz1ev6d/xcAwzUtL69taLWN31BLAwQUAAAACACve5ld
Es1KfgQAAAACAAAAEQAAAG5hdGl2ZS1idWlsZC5leGl0M+ACAFBLAwQUAAAACACve5ldAAAAAAIA
AAAAAAAAEAAAAG5hdGl2ZS1idWlsZC50eHQDAFBLAwQUAAAACACve5ldEs1KfgQAAAACAAAAEQAA
AG5hdGl2ZS1wYW5lbC5leGl0M+ACAFBLAwQUAAAACACve5ld+5hQDogFAABJLwAAEAAAAG5hdGl2
ZS1wYW5lbC50eHTtWltT20YUfs+v2EczA+reL6Z+SALpdSgDpO0002FWe6EahMRIooVk+O89MgbL
xoRLcFonerE1q3PZ71y+PRppNBqhvbc7CKGDUDevrDvOy6Ot7d+pMDu2yf4OL0b3SXzjbB4Kb6sN
l9u6DnXiw/kLkEfvQ1XW7DC90jmEZVA6LMZahw1YS47KoSFDFO1Jll+MFhlCVTgdYVQ3pTseNdVZ
QP/YPB8xgROmCKPypEawULoRYQQrJgxFdXlWuXAI5vJ6RBkhiqOT0NhRZNGlSjlODYuWGO8lYyGk
Inhq4VpyExhmzntDMI/RpCKlkVImpCYuDctBFW1eX8MiKjEUE2mmsKhgDBslVwUWWQCL6URjLhSb
h7U62SK3a1DyhBImmJirQU6Wmaz7G/I4q+tPbsZ5I3c0otEJ1kxoehMDJhlXWuPZEChDOb2KgLFU
CSWkVCZSpzS2jrgQaaBBSOGM56n2EitpOeeS2eg1sSJog03klsjnh9MpVdNWKpWyg4drSCnlK4Bn
QetplUDpCaLn8HC8Qnim5UYwaQkSmmeu3rheHp7HdRx9lpajHzv8WKIlxWZ69hkMeNkclxJDzIR0
KARDeCWodtQIipmhhEhFtWA6aBc9YUxCnSjPeeBKeiK4dtJqw00M2C8BTqdGKUsoVoqqGTwM81XA
s6DnKE3gdCN6Nj+M4lXCMy03gMNh/1000G50idm5v+Hysjz95CNu3sgd7QbHW6KNkGrKoZTAnCm1
nIsBV0KLCevEALwSjKRREaKdt0ylCkuYFiJVOEplNZfEW5JSb1KuUi2VktphLBU2Wj0/ok6FCg5z
piIYTwcyijXYxvMk8v+EtKDpjDIJFkYYMw9pNbJ0u++Eku0zDhd8ru4k1ktEtLGxgXZf7u8P72o+
NIDiMfXaGPu90gsfD9GAJoo+2MSt4WCAE8mfpE6v9Yl8sP6tfA14whWoz/LU1hsudqvSn7lQ/eBD
0WTNxaL6yCb3bkqDcD1Ee0OkJfIB/FTgtizqdeSzIxBBwI4pYYYFgiPXIV1HoXb2NNTo3Z8Pd/D9
ECmz2IHR1HhNnYzYB8bi0xy8HiLGxGIPMEz5KCh3zkairXyaB8gRgSfGhR5sKlV0PBgrhIhGPM3D
zhDBDHhHmDoms6IJVbQufHgFfXm8n70PgzUEq5toL9ShGaxtou7i/tnJIIWdpBdNWJv8b6KsTH6r
MrB0mYy10LObBYGO0a1gfZ4VrfrAT65Rk52E5AB+1lF5jNKyzMHJVjmW+nbD/WULYKbqzDUfLjfR
dlXBcqiqstpEv9r8LAyOwwWyxcVa+3OZtIqf1yMIfF6H47WOy+1WFFTARFYcjTdUdre0m9usGJze
pGli+m2RNYOslYMCs42dvX+ZtPc7VvYATMfIoLjSBOErhbW2hqyf03gJLjx6x+hYbR1dG4BAxNjK
Sg62ri2BlUl9dZSu7ku+PuPnZfM5PLUSt/081PTa1b3HmbkjrjN427Z7cNONV+/J3Fimo+Pysg5t
sxfhvGlL+Xqn1wpjgccotOuP4MGfgAcZJz0P9jzY82DPg18tD/7c82DPgz0P9jz4lfPgH0MkGH0E
DX4F1PKdPa0HrjlHroS18yZ5ffV/K9qb6IciloNm3Nzt7hp0AhSQFG7n7MSVVdg6uDgF6XpSlm3F
uzKvr6+nO28r7yAUNfDLAsfrqJnwx00BQ5IgQ3NM0m78S8DR7uZLwDG18pyktJI88wZ4hnPez1v9
vPVs81bP0z1PL4+n+2m+n+ZX7ZTdHSKl7zhkLeYhGOyFkSkJM+8C/8Nj5WlJfURItj7yalErJRRW
wvDIGONPfP/6yxBpwvqgd0KyvfSg/zhETN0RdCmZj6luv/hLDcezb4xnvwpY9GofDWRC248QWrEX
/wJQSwMEFAAAAAgAr3uZXZIqbOSoCQAAcRsAAAwAAABuYXRpdmUucGF0Y2jVWVtz08gSfrZ/RZMH
SsKyI1mWYwecgiVwNlW7kCLApsqV2h1Jo0TYllSSnCv+76e7RzfbMbC3U3V4iKWZvk1fvxHdbhfE
/r1M48zuXcbtTqcDbuP95UvoWsOBcQAd9fPyZRv29wEAX8cjCx/gVHgzSNI4l14exhFkMs8O4YOU
fvcsnscLXPLi+XIRZQb48UKE9JDKRIQpaH8oXSX/HwYcv7UGll5pOeibfdJylog0k3BNkiTKz+8S
6cOljGQqWG0axzkKXogE8lRKA+Jrmc7FHaRLUqgYwV1G/lxmoJEas1JzYI6GI1Lz+pcT8MMsEbl3
ZcDPHz+e4nlSlLSf5SLNl4kBIvKBTtHuKt6x5TgD4j2W3lykaFUWL1OPjEylFyYStSdLdx56pblx
ikteKkUuWZrw4yQ3YBbic99k22xbb3dK+cOD4b8hn84++Sf/teFfkMkpaDuObXIWlk9FIgZpvOjB
cQxRnIP0wxzcO7jCQ/dom0l+evOfk3eQXp6msb/0ZHrG3mt3vTjK8q11mMCeLaVzYPVHfccd+UNL
Dm3Tc8eD4cCRrmeO/aEnA9sZDuXItSxfDHHB7pvWeIi2BSPf32t3dgsfCHcsh9ZgaDsHI8uxhmI8
Mu0D58D13f5YuoFjBsNxYNumHUjvwBl4AzEI0AhPeiKwvb3Cy2/eHW8fCpS7RvZg4BhDdJd6GrG7
Wimof2Hc+yCFL9NXOa5iskcZrk4vsChPzq9DeYPFFuEOVwEWS7FzSq/tTsuLF4nwcrV8fE71L/1f
RTbDvUTMZY5pV+zRKrLlMiV5WXgvWX+UDwdtWNXmOpZlWAdsr2PZht1XBrfCAC4xsE8mMJeR5me5
Dg+03kplvkwjiKBDBAYd6U2aforkbYJtRPpv3r8lulW722p9gcMJ1kya986kSL0rjWRd94rT6QYE
y8jTvpBZOrhxPIcHKORXVNMvF733QdBh07W15V9kpMMRBOFcwkonhUGcwnP4Ai9gXRM8fbolEYmI
s5OLmUQe7L8PJKKVkNFPm9S8LAy4p52EeA31UxiVsCVMhW4TheBCXEtg7tE7v61KqvvCcFZfkt4X
pOhbWsaoEul1r4z7ZAJRiE6ijf+xc0nj3/UuyXjMvbz+ff8y2bqDean2ML+uKsJNHyvqR5xcMXlx
ckfJPhVdIjm8558LMuenuxytFV02DDf490JZxdwrkPNMfjs4RSC/GZwyFgUt+TMOAr0RIy706RqF
F/vyovfdiJX6KWI79Hw7cNxbPkXIMKMOs8ZuQGWc/v8dU6gq9a8xr+gPdsgJOVkji3gZ3UtrbGHZ
fu1+MS2cwdgY2cW4KHqsQeWu2jVBkldw/OYczynnPoQZiBzdZve7Ls5ePjzKRwjYg49XCLfQOkjU
ACBieYtBMnhYC8R8OLA9RCu9dofgHGyODMjydIkNh/zrwtS5IHH4HMESTzRqd1ZNxnoONfnotExu
93l0+bLB3O5QAWylU7IpEB29c67pUA9H1njLuVaUR6JqApcLb9bEDxQwKPOQkt4AjuYh3PZcAzAz
6Slasam1oW/DW2XVqdKh6Y9YxZZwrSwwzto2gYFIkBKfajMiOus5/r6YgIO/ZbnR5ow2zef4+wIG
+FOV4rVIoRkVLowZHE2gX1YE8YcFf4j8URe1hHUxt9xpeIFFY96OzGa1rCpxTy0a/mbJ4E7NC/iK
xjbIkqmGcvVng86MZG0e9AFdyRHXIl11SPyzqgOSbLiXWF9jzDALHvNadWLMYiVXB41/De6gOpuK
pkc0J034+hWfjsBRJyh0mth5BbbpwhLy5KxMy1Z2E1Iq8VGJyRPYz81DYp+Rr8olq1qyKir0Y7Xa
b6zWtDY++DIQy3l+uNsirhOM2+AZ+xYb2qz2GG1iRUw5s+mU2mM+j6j5b9TYa9Wlf8OLSHzzGYGm
ljbBqAGMELkkDOwVXpjhbadAn4RJqQ4bkPTHS1R7xjJqxSg+TeO0ihYNpgpIHMHgxYu+uRYybIGG
Kl5X+NreAqWjbQSWYR4uwjzb08tosuxiTJ2cv5M3zfOqM1an496qKxuI60kDWzU1414pvpx1jUEH
k9IxlRsokXjw471QnuXCnUutwcqDPzRgBzArx2nI0xgrd3NAq9Eu8UJ5OCl6WNVOficjKC7sAxFd
ygZ4fCjgJI0kRcUdUqe+oYKgRndR8bu9j5fdeCHz9I4dr3rBo+BAaakcoxcG8OivalS9UZ3yi4KO
dLzq9UglJ743oUOxrMbuX7KZlBTYBMtsA5Y0+tS1GsNcUnT/O8XoFl8CDkF9Rene2/uhf5vKYP+G
U44+4RDt23efP3AcrkRG1SOKsIQRRn4Z+RgqxYD5E/oyykNPzCGPiXE44C8pgCnO4zzDm3VZ0Sfn
peStQqavJQZ7sCjnzEt5RE65exZNk+u8LEQFRgZjZ2z0GY04pmMbzkChEUIzeJSi8BJxN4+Fz583
Epl2szlCCjy4TGXkKdyRIcOCEd+CYouZEfQWIqE+otE1qWwlazOymM1oLgp8jb7J9aJB77gM09a3
LsSKdeelmAu/0kVFQB8RhoSMg94ZJdwRZSi+KndpalWnSb0Q+VXvV3H7idGNSr7qjrY295ttcu1g
rbqB7MAWlISNK0Xphe/7bFV+QDjB/GJMZOIKnvb3Zn88Pr8R89mr/HOYhbmGsUoNtfwbLr9P8oxQ
kvqiiJgO++axdJeX6mVVtLFMcZyhdl1lk7rJUpHXBlT9pWjyZSNaJ6lDsfadgRVwGauKA++Kst4H
f5mG0SWmoZjfZSENgRJ4r8MjXJjHVFR0IaveuOiVY1pVatA5NHd6mFETQIz/lEnLtlUGuDkoWmoi
x7PKqTWIUXFEbILhqS87KAipMasy1dvWc4wXd6ZYlWTT2nUV8Koz7UGB7kKYwaihuAvVfJ2OWqlb
ZgPYUZNLJX9+hRwvE3x5oFtDEN5y4XsxdqpoSbt4t8jEAi8fLtNTg8gy6m/EeIM9DXAyLXoKMP5w
Dm8j2Nr0NSBbfkYIK0c0BlA9TNeHUHHMaibXtcijo3AGJ1Mpf8vja3eJTF1w+eLAwa4uFG4tpfQ7
rHkd+2uBAPXn60AEtoEI8LV0vXaePFJeWxQb1bUxKH+8wki9GgTfwVqqWxpKRWkbdWXCbTQRqH88
AjS/hxh3VmKzXzyCdmuLKvy3Gf4aGTRvjDtPVslpnI64N9xDB9YYasIW1NwR4XIcj/v84X3kWFb5
P0B8/OCy915V25qoxrq2p74F1EErxvYPRq0RkAeV4WaR3ezfnxltECnmrtpf1AVAQ3+1WvPLpnZ2
yj+g5E849b9QSwMEFAAAAAgAr3uZXRLNSn4EAAAAAgAAAAoAAABwYW5lbC5leGl0M+ACAFBLAwQU
AAAACACve5ldeiiF6ygDAADkGAAACQAAAHBhbmVsLnR4dL2YTW/bMAyG7/0VPnaHaiIpiWQBHzZs
12FYO2C3ImuzYWg6F3WBffz6MaudWE26tkukSwDHkh6/FvmSctu2zYeP75qmOZ33t69n55eL7uub
t58w6umP7v2s7w/aR4e8PJ8t5t8vZjdH5wu7nPfuYv7zwCY0v+c3XU9nn+8mndnfNuvs1tZxX7tj
kHDcfJldfVv8arct0fSL7rZvGVhQmqvuYt765mZ+bb8/ZotFm9BpCBzDVd/YdXfeAiMhaioDhwwe
HSoJTeAQRDX5MnCcwiM78BEIc7gwllQOg3J2SJH1Hty2oqTyAR6DCyiJKwn3GTs6xiQKleLtTjgO
cHTCiX1d5QM8BZdsfylWzbQBzt5F9oRcKd7ulNMq0zylCFhV+QBnC/YQDVg100blasq9eNkMuCeU
hMtvfb9DObg/fXhYG5KIt5QCUMdBo6wDNKAyoOyfm1UBBLcETXYIBdFe2v65WQEAKwAoESDjMvpS
egcLRO+8BaBwLb0DF8x6WQViziUsFVdrLpjraoW4ytx+yUWQROX3NzN6i2dFYqJML2IoFVej3uQk
AEctH1eZvZN3Zqd+UlUL+wat/CohedJaeUQr30jmG2nTN57p6bijqePkaUPkCFtMnRxFr5P6Q16j
4v6pkFM1Esp6ZzQA7rQxD1AzQ7fuDkkkTKmwU7r/UyuMWoXMZWIlrSsqakixvFafUyNC1j+XCqfM
yclBCiloJbHjacGByeNaqTNQg/NRyydO7uBOogJUk0qj1CQ8fcNlM4dWLhE5bbrEE8x70XXXOzTk
96cPD2otN4Fua8g9OsLgJ4Vm2TbaP/sHZ/YN4J0d2Oz+mow2lCXsn5xZuPLycxQq5eD07KPikyWP
Taq3048HmjhqackDWXTZLkLECpLzvtwaVcZkR9cK8ZV35p6XnyOEpJrmFTk4st5k2jQWzqmxhqVl
K2ai7+dUklKaR8NDtbJtd3PJFLGU5LFRBrHCbUaC1XKK1gaWYlTeklRHR0fN+1cnJ8cP+nxzGJxo
/+LvQz4+fOun++YQHOLT19g4hBx6F/z/zcdxAf8MERuv+NC6LrH5y3kHfwBQSwMEFAAAAAgAr3uZ
XRLNSn4EAAAAAgAAAA8AAAByYWNlLWJ1aWxkLmV4aXQz4AIAUEsDBBQAAAAIAK97mV0AAAAAAgAA
AAAAAAAOAAAAcmFjZS1idWlsZC50eHQDAFBLAwQUAAAACACve5ldEs1KfgQAAAACAAAADwAAAHJh
Y2UtcGFuZWwuZXhpdDPgAgBQSwMEFAAAAAgAr3uZXW+eMVeuAQAA3AcAAA4AAAByYWNlLXBhbmVs
LnR4dNWVS2sbMRSF9/kVWqYLq9J96GHQoqXdhtK00J3RSJpgPM4Ua9LXr6+SJiSOHVwKLngnxD0H
fZdzUAhBfPx8IYT4VOr0NqbVMF69e/8F2F/EafmtnIVDE69THMp1jptZGmKtpcpcfpy1efGrbMaK
i+6PZtGum2hxfadaTM1NXo1zr+eij+vl8DPsMxKb8jUoUacxrcK0uSniexyGwJLJK2Swpop2Maag
0ThtDDlRx5tNKotmN9QAqLUlsS5TDD32qbM2EXjso/Y5G8RSOi4ZYjsb8gUVppy9VtT3vuMOegDk
Zp26chyqPg71HstKBUax9QiPWFpZ0kSngqV3sVh6bZRF1ttUCuHUqJ5GkJw3QKztdgTJHTOCh/u4
Wtb68H745zLuuLzQREQtTcNDu35YgydiC8+WoL329zsAIOBsGVwCz6DQg9amKRhdcanPGvHW0mai
QtZkzeSSic6T74vKR+B5ElZURhKScbwF5JQ6BaA97UMC6axTSKcM9Jg48CA1IxP+v8TNZjPx4c3l
5fyl1olzchKpvrpDPzi+99NsHiyt/2uP3YWdg2Ru+lvd2W9QSwMEFAAAAAgAr3uZXVLlpwtCAAAA
QQAAAAoAAAByZXBsYXkudHh0BcHBDYAwCADAf6foBAZoRRyHINQmxhr15fTeXfra3s+Wox+eP7/H
U6Y2kpowAEZhV0AKE2fWugptMzo6UaVYBNMPUEsDBBQAAAAIAK97mV0AAAAAAgAAAAAAAAAOAAAA
c291cmNlLW1hcC50eHQDAFBLAwQUAAAACACve5ldfr6tIzkHAADfFAAAJwAAAHplcm9zM19iYWNr
bG9nX2RleDI1N19yZWZlcmVuY2VfdGVzdC5nb9VY6U/bSBT/nPwVQyQqG1wTQqFdCpW42u1uWxDp
gRZFaJyMiYXt8dqTBDbN/77vvRlfOSh7aKX9QDzHmzfv+L1jSHj/jt8KFvEgbjaDKJGpYlaz0fIe
lMhaMOinD4mSW9mQd3b3cMGPFH4Cib8RV8P8u5XyeIATSQcTXPKDUCSGJhV+KPp0OB3FKogEDuEa
FcS3NDRLozjjPozsZtMfxX02EPed3ZddJft3ls82UpGcXr0Fxg5LWSDdS8EHIj1SNrP03jce3omB
w657MH1/dcFVf+gwkaYytdm02YjZ/iFrNxsTWMRhcehIfQ2yQFk+cHbK5fNEZdNz38+EyvaZSkdw
86nwRrd6MnMYimkRfTeUIAjdhVc14s1N+A18FrM37MXBQadNy41UqFEa6zvO0vRDEAUK1mfNYisO
wmZjZjfxsGBrh7hAZ8t9R/+IJp5LUE2RoUIRvxNWXfsYGRm9b1Bvo/bkH6udsaWKg9QBe3PIQhFb
RjT7h6qPeco8dr3bQ/jBPJR9HqLUWT5xQSBGWjSIwUee3eHVlne9n7kfRNxz2DOiBIVzm1wHPa2v
MQdqtc8y5OUwOINj+DjsGFG/zzyUJSDP1ZwBGvMwE3M++f4dNMXxcu9AvLhnaBbfamWIYYY2Z1GQ
RSgLWx+3wB82+dAcBmAayYlHc1aNgxMZJbyvHosEhw2DWDH4WxITmouBRT5FM1ZDJKnAqHagrXmD
uOirhIdCKVFjA8aJYaYZJNflRm8EB19NZ/964K1GIIHPRhjq0ANXkdfZAaMJSrT3wqI1IGOYxtyP
/P4LrO90/nO4RrCLx0ubTT1HYxOv68sBGEASCdn4Gg/0tKprsE7y5mpr15DykLn13iplSBviD8KS
m6wqD5v4ljcCEdLiao6AQ8aTRMSD/IzDkNI2hkoq+w6rAGo6IksbDzjEFnPeQhKsRIbDijtEHhqf
oYocQy0L5e3p2VXO/ULTWYptmDLjfiZ4p1IqtKLM3HdCiXhstX47uzzv7tzA6Zcvb07OLy++dFtw
LxawzMA1L2buu1B6VjH7RQaxhRwd1tpwQbmWvZgh0JzEywbsvSBvKPctVzy0oDACajI5SvsC7rgH
RaH0FjnBBzjfUEIYUszw+FaQKJnhcjmKS2GOeSYw3w5tExwLuoNteR6AoD/mDEwh+pABUK3elJIK
u8BKisepSXA/iYlOPBYwJgq/Gt8XPAWRIKx1rKEhkM42cU4QzKazp18NwnNzQa0zAIZPZ3LvMI+w
VOFTZFbKQu0FZuDGNdPEuKdCJGe/j4ApiHNv5y7mNhLjyLPnLm9FQvEBDLcotwPUoQkybjZCRVSQ
Igh3gpsL+bOb8NgiCuV+kLdQQ3weBeHD4XpmIHO4PmAZpJQMByYyaA2tckMuwmlfK7e40OfwCdRD
sQMyLYVT7jnHaOqY9OpQxkhUaul1e0M3cG43+ENI36rU3dkcsbdAXM0NM3uzSpysIKY8WeUMGj2d
MxL/gLPGtA5Dcd8PMjEoI/G6Zxot9NSUKv5U9xdt01sQzH+mCEHuULX0flS2H+jy2WxmEMPHZfy8
v4Lw+ga5V06+BmKCceSTkIUoEA0k4BLczwFfg6zhjWuoB/4rOWOILDIHrPMxkVoEd6+YPHYtGjAo
7cZzYuDMsUHTjCg2oDoGvYJbGUHiHgDLZAqWFAPdIgFYA32LuUb/DiFDDD0qxfRwwSRlAUSqs0Iq
CTWaSirmp7b9mhYOSh1f55JQWEaQ7fd2d3f2nJLiOZwwUnC42fMq7ROGFfbfzvyC4Ym5jCM9cMM8
eqQs5FFyjMELgjh6BYXnVSnwecHJOx46R9BY0HhN52idqrRsKw3rj8KQjQELLWKOcuHNNfOCZd1v
aQBFlRvYNYaeWfFyUrTfJkhTcQh2KFVRgE13FFkAJxs9VUwWMNSaDGUo2CC4hSrWqgIKn5sGTwPy
aD7oUl60ANu2XYde+zV8D9judgcGm5v5XQYAdP49oGAH0ljuWrvi+pwgtl5t/9Sx2Sbb/t87HXWS
0SMeL/yXp77DWoqRvFrsYzGBrHYi6RmChRSLNeSbnVLo+Rw1ny1yoEnvUcZYwFcwXl6nUVC5zA4x
V8FYoP7wzmD9kGdZUZZrRpjldQAkMmjCEfRzNCjwZEpFhO10pU5Afpki/TrbcRhWRcSPXZt2aJrX
gYb5N4n77sRkK3pxoD9ZvvVRRF3FVVY/gIDJd6xneaBy6nmJ4JOcVFkK/WwqTEmig5/bhbWQasKq
b8nKRlL7V4vZmJj2akWXVpH2V/DRUQg+sCart5LcH0zAE/zpclXKfnUHOu76o1WnMnw263+SzJui
U1ypqXQhoGdl2Rptbe/lGsxqZoD7qraod5rmQf33bbJsS78oS0H+QuSJkCemxyGu3SCGdMpzGZeD
LE8ai20q+Ab7TTQkfvEsLvMQ3r2PtJtwTMcQGE4LBLh3P0sQ+AiPPueViV2P0hk9nWbNPwFQSwME
FAAAAAgAr3uZXcrhf8Z5BAAAnwsAACIAAAB6ZXJvczNfYmFja2xvZ19kZXgyNTdfdmlld190ZXN0
LmdvrVZtb9tGDP4s/QrOHwJpkhU3abrBswN0QAsM2NZiwYYBhjHI0slTYp+E09nxS/3fR/LuJDl1
N6BYPkQ6Hl8ekg8p12n2lC4FrNNS+n65riulIfC9QbHWA3yUFf1vUDrwQ9/X+1pALnY3d9/9kjZP
0Gi1yTQcfW8Bs7v5Yq+F70nYlFJ/75/66h9Tnf3d06+KAljv9sb3sioXrZFfbGQGwRa+NZZ/lOI5
hJrsg7rvLQQl6p/+NJ7R5Q7GU9gmdboSWotZnZDbue8poTdK9pSPH4piDBjuzeugThBJGMOPCL0Z
wy5ZxPCzkPQmT4SmlwMh6aWgwPyVVfKbSHOh3mrfa+pUNiiczTneFk0eUOR7nIBo8KKXAokZbSum
sqKX8iDYNWEkFNfX8JFa01QblYkxHISqmtvh4fa6zHdKFNfPpcyr52RZmfIZZ7+KZ8IcqD7GGNg7
u45B7LKyEbnDS1hjuIiVxJ9jDSHo9Qn9KVWpkMpTFibQBEbw6ROshAys3xDu4fVkctPKLQiSv5pM
Xr0hc9c2Wa5i07tFmgeDNcZEuFRXWJXrUjeD0PdOvrel7l91UI5qDKpNZexe2izG7gVt66oha8OI
EforKgV/xcCMUqnEAXF1ImSY2S5BDmFqZIlJmOO9SZjPyCGXuTmYy6HRJC9fSNAFWopqLbTaU3qU
H0WlaBPoudgmhm9TSOtayDywAuvQse+IhjGOBiGIrf2QvJ1C64VwR9P+lY1KIZ08MqlwuVs0bEpg
vgoLW3dQOiTdBYejDZQ8rMpMPOh0sRIBzbltKBE+KGN4pAaGsKiqFRzBVrfVm5VzGnVE3IkejYhC
I+CLFKhxQYq840Fr7JiAFoFR4n2DHJ4yp9tFFP5bt4nOjohtp2u3yHjlse/QEoCpNJ0aYtWWWHfm
YBhJibTHjpFu26FF6LhY/xcXGd1nRKQIUxsgOnPMrXKFj8nb1+yul6v/AbEGoQnUbyyn9j/4p8X4
Vgf4BeMPWAzECY6Gyw2fL5aaIdGov6NGSMK1Tt6RWhEMpFimutwKbOx+VaU5mTRC20WFLogfi9D0
8dwNlcwqUZz7qcvzXA3X+bsP71lTEllGhq+0cqzvqytwbG/tS1I1kyRShdwyPOUpDd0cXR4i1qER
silFPRFR0I2R1xjuukuUFOVKcOCE3yLWHeLRukIVnT6JbvpsBkOQlvV8jZxN5DBA42FrakeL7ymA
RKPghXvH2rzRFGIxw4KBjGhsyS4kiMvKNNlgV4llBJpgVRC0xUEa30ypR1ReezKtOJ8iTNK57JY3
SkifskPH4WUL8qbU71LsapFpkXOX2cPj5ea5T6pt38UdaMr6cu2FUSc3v5jONPjHU8LLgvvG3SWS
/YCLdgLn0akeX4iCumQfUbHRNIpM4mc7rm/EX6Q0hgMp8JKJzSM63zRc09R6Nz69FFlARzqcrMrB
JsAArN7B6mHVSdqqZ1W9p+bM0iFdjw/8mBMA/n2IcoaCF/ycO3JJ+mS1lEIBkRBFxruZ595w9n/e
nA1zJzS78x9QSwMEFAAAAAgAr3uZXXLt7wwDBQAAtwsAACQAAAB6ZXJvczNfYmFja2xvZ19kZXgy
NTlfbmF0aXZlX3Rlc3QuZ2+tVt9z0zgQfo7/isUzZezWZ2j5dVfIQ2lDb45eYZIyMNdhOoojJxoc
ychyS6bkf7/dlWJcWjgeLg+xJGtX33777cq1KD6JuYSlUDqK1LI21kESDeLpyskmxkFhV7UzD5qF
2HvylBakLsxM6fmDqdLCrmhpIZoFPZWhf8N2tXCLB6WqJA1owcqykoXjYaudWkoaNitd0BNPc+iU
h/wqjSK3qiXM5Je9J3+cWVFIaJxtCwfX0cAC/ZTJx1LMpD1w0WDBSwQl/xP/okEhqqoBpV20jqKy
1QUkDrZ7/lIg6wOX1HD+kQLOwJQlWTx9nEKCzwyktcamdOSlsDCF892nvDUa+PDzE+VcJUd6poTO
37buHZsn0/P9jxm0foJe0/S/LX7vmVRSJ3VKVi5f5O+tcpJ98gJHtrODNEjXWg0ut/kmFI4hpZB7
9I1l01auz5+sIfy2cXz0YSxrZMygALTUrkFCzkOcjqnn32bJM+tT0KPXn3UqnLqU41YnZfD9ClWQ
gRVXHc0zZQkMJjzDpyk+wdSYCjnvw+2T7yzsD+F+L3nXdh9YpPmpvPIqSPCINIPFPni10pskXfvU
UWz9sIpyTi4Z4MRZKZaHRpdqfv364T48yuBMLusjhYcg1gxGS+X2gaLsxJJ6eHAdXA9B1LXUs4Sn
WQB3WCGhlMnnEJKlVQXrAIrS0OOflqR3Gw1UGajB8ClfSAcEvCMqQXngkIsJbUnKDByixJhQH2uQ
VSN/Yvbd9k5GffKv2TSE4ixqcNIuE8Se8pQVsEbfmHzO/RnW70tsJpWZH40+dDKgigulnZ9xJqkl
NAQKyd+0h/y4MtOkm/1llE5Mkx9LJ/VlEv8zGr+ZPLpAv8+eXRy+Gb99N4kRRrydI+KYagS5knBv
yNx+/QpUPHxOCi/gMTPh8lfCiSqRPuISE3eRAR3HKhAamyCbhN2s3w2gl6LBHOIIT2UN3IoKqRZX
ISpETnok1Xsjet1HyPtvIBoQpsGgDB44W2+FxVPvlvi3HkFzXGCLE4Uqba7Xv34gCe5K6K4t+twz
FOPViWgePufRC9jjwc5O8Bc49CLtSMTiwFIm+WztwRCtGZwf766D6YAaAJq4PJRZkvr1cDPkx4eb
FYIosJpg8+pvuZw44ZqbBkTP5k1yXwRj4fgU2nBqrjYu58YFom91LG5Tma95DiyYzDo/E6ULmQiX
/uz8aXh7OwnfpyEkgrdyJoY3d/s1uI+Yw3Zf3bj9XrhR8yMp69HnFn1u0/YMcHN667xYfhHY/Kmk
KywsyoqVDTZ7jN5ovDYs6kvOoHcJYIIb01ps/2baSHvJO+ObuE3r+qo9ktRjEkSQ4xyT5QTjyb+5
vYMbrNl7Xuk+Dk4Cer4jCs3J2uAq26qigyuxihHGTWguPzHzMolLsVTVarjV0M7h1sxndrjlkPGq
onV8mILfsNsLbm80XyL+4dYX9H1nM+Amyd5QMyjS/MwgyAPy9pvoTQIF5DXbXE7YT/Fxg6nU4193
9Ykc3e6DLw8OX5+8Ob5A5WI3PD18Nx6PTs/ilKQT78aBMi7tOdD3Vf5eKHdsTVt3datCYStf1qor
6h9W5tU8P5jNkt2uhnwn/JahmSwlHZkf0Y0Xtv2vLe0HBYV5HtGV2VXUIFxoYRbU8KtlXwqsr7vO
I5H+WsltEKH2lJ5J+ipA4YMvQP5+Rqa2LnuK3YBcJz0JEOeUuqRr2Gu+vdbRv1BLAwQUAAAACACv
e5ldXN0sPQkJAADtHAAAIwAAAHplcm9zM19iYWNrbG9nX2RleDI1OV9zdG9ja190ZXN0LmdvtVnt
U9tGE/+M/4qrZ5qRilEMJJnUgcxQQp5k0gQG0rQzHj/PnKUTvrGk06M7xaGE/727e3eSDKYYSr+A
7m3fbve3u+eSx3N+LljOZdHrybxUlWFBb6Of5qYP/2Zcz57yJBPV7g6Oper3wl4vrYuYVaJ888dR
EatEHJid5z+fGRXPg5T9RAtvZSYGrGJSRaeCJ6I6MAMWp+f22JmpBM8PVZHK85AF9sipKAdMVJWq
QnbZ25ApDtho3x7JeQGSJv8RKhemugjS8BWt/7DPCpnhgY1KmLoqcEh0ehtXvY2EG440nhCRBc/m
Z6quYnFZjVg1YFr+KUYsjc7g/4BlasS2tq+IN8gaHeXSsP3VDIjelCdBP5day+KcxQrsV4jCANVi
3g+Jvy6VsuI4Td7/8UksTkV6hgsBcvks8vKNBGF2nr/Y29sZho3ud+kmUlEx4hAdZkqLAI7quOIm
niG3nM9FMJ5MLwzo9uLZ3t420O5tzIe4iJw/DIkVTICSQ+KD32yXyNuVPbbNvn/Hr9fs2Q1RwE+i
I7yyNOgn4tufuyP2Ych+TPoDOBF6MsjroDYKiA2RWDN+zbaH12eG7MkTZAfK7/4tvx8XI1aoIubw
R8Y8YxwI5NzIeKusRCq/sZJXHLxFVLrvLgzO/lboukRHF4m7okyZQ1XDvYFZwCKLwZLj/Q4+c2C+
SC1NkA7QaZrp49Loy+M01cLoETNVDXZ+I6b1uR1cgbwQKYF1eeASWvcmrRqum5swAiO1YoCh0Q9o
m9f+uuIlXXKM+zu6/SrBY0ErVKtjN1Bzbady13U81aL6Krq7O9NBHyPJufjTp0wm4PbSSKFZWqmc
mZlgqpLnsuDA/CuvmJlaIT/zaSY0sTHT6P2bsTVOCYgAMTSxpneWJ6p2QR+YAEMZLDpgi/VC/zqL
zxelWMEAp5fIr5LrYRxPKmXUCpY0fztPEvRhHN9KkSUrONL8HRwfU/OPwszUKkHswv0k8WZ8uHip
QpxsQtqffoWTe82klQ0nNzeJ1LUUFM9EPP+tkP+vRaBLL48uVwhxUwoUY/3wagPKBRnGUCmZ1b6o
87OSx0JPfqKMckJw974ABLY7tfF5lhv9YPVLicqxNm11+ASN8g59NAr0YRjMh4MGzSGjiqLdGYYI
TdpEhyrLAE9VoR0Dy6kzH4T3sZaF+8ZWAEg513ORAEpeZIonjBfwLaotxFgQF9KmKGLBMDOCeXKA
8AHLfxUFmiiNcl6CeQuUgWAWUK3NptbgOD1oIdvvJNO4NAKy/285kyz+cSbRbGUuAVYd9q/3yexO
9HDJH9uqRVMZxOIZL6CsYkmNHgGG4tmFlmRJSiLoTVM2fk5VBIwzhZkWNNJ+EIHYjDTeIOofwfQo
YDAdj3QERgUPeUI7kaaTatzK2zgYGRWNMGI6oiuBw/gN/wbsF7yrEZteeSJ0mJLnUqIDS/FMi7Vh
q2O4H1YYbnXJd7fxgLj1wRu13++ySNTiixSLADzAl57EwHN+5FztyDqxVLzslYVYgLEPFdXo6JdQ
/3jR58PHlkVZH3eyuPhc00Yu+DA2L62fDJ2PkCLvqM/AreAEdj1v3QjD++rqQTZ+/DC2MLSqKqRe
BdfRzRUNZWECCoiQbV3X1JWOFIMQ96jvJgEZBT0S2LIEcJJimgmIDuYPbcLai2cBxVgIhScSuA0w
UGj1VVQZLzVVeICTDPDaNGAB0I4KAapHlJ8mFJ4OQjyC2PyE/R8K5hWg/diGuGRkjWhFcbvdmh3B
Oi7B2akvMlQclTWa6gN4z4B5zb4A8KxI0F5Bm5xJfGebVTxRuuM0cHKG11lj/nIqRycgA3mQZb0e
Z2c8YgpXMbbsJ2zTQtI0XKpGbMt3UJaiSAKrJ1x1OGA1DF4G9jAMITymt9cmTVnyzwAU67job7b6
9fugRJOiPVCAcU5cLrf+7JCDkCHAukKLWNv0fSZiQzUEABlGXdi7YbpTsQAfCdbTEYTBEOfJUZfE
J/HNBJa0X3N0oH3tzEgVHR2/XZFLaEdbnUrCF8wnjFQhNIgtHMB4rOWEZqJ3XM9YU47UdP220ILF
90bkmsosJCoHWAm2dN269QLwHdImjo6KxDm03NyGHn2JlvNZ3L3fUBjDxol33o3ZMn6//fTlFPkF
Dbq7UDSh/wRq8O2eKnw03RYnnRra8kPVvIX3OzZPoxMAvL2WXUOnc4HX7+9eNFFuR3TGWnVhZfZf
exMBHjnzAYgDKlzCtQW5hz/d4lGOkHOVscQCa3bfBgRf/paaj7g2GkCcINvROKzN0nnY4QHRLbcu
gD7cAbE1WyX0RCQb2gcqfCiC0biZ3tqekE1uAkIjEQjDLVBa+VbsbbqG5gVPY9SX7bvhqSgvqZeC
ctQMGGgGX5YeoA3Owt+rx8SZfwFmtOGVf+NCd8eyxmKAhQeylm97YWGP2RNgdRy+vtXMd70IQvmA
xO2zIIaQSzuWz5bl8pptv7jx6nWt7G5fWH1jl+GDV7998Uop2pySnVJDdzpnm1qbeuS+ke/csg1t
ED2wsodbQaNQuOWl2dreebkyXm+q1ea9jmY2nBvdXEmwDC1Oy3GLPpPW8VcsdqApiqKwdyc4ufta
G5pWI9O/cuvljbfu9hIsv7aA9+6Lv0lAt1O2uQl3r/uOs9GKNGqa13h+CLNI0tt7NHH8Ca/8kfCe
Si8r2yKM/4GiQ3ld8YFNRHAWociaqnR7H/toO0SLtROFABGMSDpPL8LwV+wAfzRiUjtjQJMMQCjQ
HUHQ7AL6sEogBeybu6/FLM34eWRTDn5qZsOUE1C5n6LALRcOFNurBe87VOXFL3UKMRRQ2aFwoysH
7a9Q2E5u7/iWEiKzU4asW/Ai+tX57k5AWSmN3iVVdIhPg7rO6ZyV+7vrHXBE1qDz8ynKijoFvrle
+u2DfoOZ4nvKt5eQ8OxOv8O9K5AlbGhbj7e/MMCfj/xcxqASSQDtO/YNeQsEOSp+yhfgmTbqoYOb
3oge1youN74+YvDEgNrE9ey1zB1PW87ogh/BU7CSJbc5k8WcqdpAC4duUxdQumtwLPwC+ugjMc/Q
qUpRAWbntgfteBX01lkGfqVUGvU6/Ss9rvSuen8BUEsDBBQAAAAIAK97mV1WCFOUVwYAAL8QAAAd
AAAAemVyb3MzX2JhY2tsb2dfZGV4MjU5X3Rlc3QuZ2+9V/tv2zgM/jn5K7QAHazW87Vpu+26ZkBf
G+5uW4ume+CCYJATuRPiWJ6tJN1l+d+PpORHHu02HHBAG9kURVHkx090KgYjcSvZWKik2VTjVGeG
ec1GK/xmZN6Ch2hscFAaf8fCfMFR01QKb79FKpapE2cyiuWA9LNJYtRY4iMYMiq5pUcS8WYzmiQD
NpR37cPfX6k7ObwSsTRGepz1+iR+9lbkIzZvNlJ21AH3RtKrz/isvcubjUhnLEGFvRcwHnfYIYw7
O7iO5kY4t/sCxmN2AIObakxFxkLWO+zjMVGgItB52WFtO0+LlVusYHHyBHZQxfJGI+ypPoPZu+e7
JFg0ix+09HiPPYJJpxz2dvvsO/hY6qQ9Dwzy7YOdEVqpjjUPfTZRiXnuJRw14R/+MmkmWcLS5qIe
tzM9lF7KlqNSHsqHeJAlzjwaYU7rmKNP4GLCOujg9+/w9JIdkqdum12fRSLOJW2NgRpZQ81GPlNm
8IXReWDBQOSS7R7ByhGGwgn2CsFeoQExKmTtSlbq7TcbQxmJSWyO7nFiACfFXBxsU9jYDhuVQcE5
n6U9HPt4KG85msmCL4ftZqavRJ6f6XEqBsaL2HYm0/NPrwDGPoOk6+BaiqHMTgy4gNB0cfOs3kcR
j+TQL8N+JSAk/koWZJbpjEJN4ITQzECIj6WNE/NB5Qr2h039SnyZmnx+GUW5NPkRM9kEnDqX4eTW
vizAJziKR/rdWBtu96L8AfCbDZvcl+zg+LjtAOgiRWsusuyNGitjsVVMJSqGQHNChkTogqAOCXj1
az82KymeXOZr5ekiknCLntRW9lKE7IxKQAJr014103dQA0ds8NGLwkRnI2OAM0wCVEjV2uxstDq3
1aRcSj5jSlxGZv85IznbmBM4h0JeiWXiuYBxrLo8AJPAK1SC6N3TA49kHHKHLBu8FXfvQb7f/mES
V8ks1gMR4yHz4oU2o0M3yADGBD31wt5RHryRSd9nj0kTotkYI/MerdIS6RXbUUW6VJFAj6hM7Imr
zDVseepRmTvLWjZ3QEnOLnfM+UiPHGm688LtE1xgNCOvNUnA+UzmMjFgXt5B+TL0tcULYq0Bob4z
gaKHqv21feDF5oY84nQHHD4taP6eqDsat8TUcYxdN8Ot7Wpf0EJlEldwFmkqk2EVDlStDkPIJ8jY
y6ZWXvMJQcNBxifbqK+IApaq2hHpSnED6hQ9P1Dm9dgPLF0yLBQ2VvkYvWBb0xYUEa9fUkB0zmmf
ledCTxwJ30AzcApNR6xvzy8+VXzsGbbtGoXghqgTG4vc0WbRZASvYx165dufWiWezoPX0shk6rX+
vri+7O5/BsPPnn0+u7y+et9tQXRa2wHErsXXY4A5o304NggUCxO8EkbEnjsWNgLAFNSFZCKBVon0
ner1JKm8OYWbzUu5I4S180CYRXENgM94y+ClAyscKJeYd9kRB7gM11JnFryTM3tPeWCVNKL6FXMl
MnAGeMxSC54T9bgjNgJyPl/8/NYzSIVwO1ggdo0ejIgtf96Ki6YliDKivT5yx5xw6ltWdSZmRBFp
fd+1C5zomizyoqJXUyw4CvApJPZ95BrV4FzK9OLrBJyEnWY5L+q+cL3lWEYaMQSBQ3tZ/2WXaM8h
iuVTlKU9bBIDakysGC8DSgdNaCR7cEvgCxI0ODYNklIEtGhFYSk6xdQXm6w6qTNAA4SVKBESbx11
ntpfMa0w8scngNBHoCg9+6DkDLESBV31j3TV77ip1yddYh0PJgBBIggCvh7rldAtBSqcLkEHdt64
J+b61wxrUUd9ImcQSLxioH1DZBBqYe/9X7QaPmwVPN1sdDO20Ekd3geuRBg1lUTh2QrA6CeHi5q6
LIvkoozANfd9gk/0eQMP5ReKq7Sxa52LQgP8zVF/i+37DNtIaKaho66/tul1UV6B9kMueH3mOUTh
fS/wU6OYeivHXSNMvrwA6amY8R4Lt1gYdIcU3ulZYRJiSJ52qq8mKv70IcbZnNC1lBZJrTz7CzJz
EkPQvRm/dyot6qfWU5ROwc32Y04qTtT+H73dNGW7usrysMxAVyUD6QnDH8pcyAvYvtG30ApEYqzi
b52tnBEyO1tDOimOACAcoEmIcR4GPQBBy2frlyQttkGiS8ln8FUVBjcagnGCC5+I2stKUSzocl40
/wVQSwMEFAAAAAgAr3uZXVKFKN4CIAAAimoAAB8AAAB6ZXJvczNfYmFja2xvZ19pZGVudGl0eV90
ZXN0LmdvrTxrd9NIlp+TX1F4TzoSGAEz3f3BwJyTDqGHMzQwhO6dWePTR9EjFrYlo5IduzP+73sf
9ZTkOPQuH4Il1ePWfT+qahkns/g6E4u4KI+PnzwRr15//8NINNNMLOdx+TiJE/xZV+kqyWpRpFnZ
FM1WXK/iOo1Emn//w1kZz7d/ZCKpFstVk8mhyKtaZNDRHWJWlOmQxpVN3BQJzpXMK7mqM1Hl9CFf
lUlTVKWEp7gRdRanAka6qYsm41c4iAjqqmrkSGTrrN6KJJ7PATAYor7+ANOd42zRddY8AWCezLLt
k6ZaJVOc7qZopnacUynmWdNkdShiGDUWaXGdyQZHKhop0iyZx3VM8JyKppplJUAOMC2kCGCpC0CE
pJ7zeFutGpFtkvkqzdIwwrnOASwJS5DVfJ3xzNfVk2a7zAByxgCBLqFfnDTz7XNRlABMHieZ+nC1
FXW8LFKBvWAmwLIspKhg2YQuGgx/uahMqhK+A2RNBV3smM/VoM20rlbXU1iuxvZjHCcVeZHNCd3r
uC7iq3mGIzCKdUvCHU4mmwpWhoNXgKvnMBiSBBDaGnMJCFxkDcJbdciFS8Bukbhs6lXSqPXEsIhp
LKfQHRCgVkfA0VrNQlcSGgcwmhprIaoSUFc0BgVD4kgYD34BH8DQwOVLpgWs82pV6DFxZpxmWckC
wYdRt2EkXhELICDVqkwBLTgjcvz5qgkJ0LICuiOKs/S5h25xM61kBricr6ATNXGhpzXVFcC8aiTI
FCyE1zgEIJdKJDUhhgq/Fp2hKJC3llXdZNiF2JdkA94DMiW8BnTMtwAGsC0sBydUjJ3JJNaIrrN1
kd1AY1rWR/UESz/j4YwcIqdXsIBaiw4sifBxBY+SBYbFp6mq6Pi4WCBwIjg+GlxtQScM4EdSb5dN
9URO47/88CO+yMqkSovy+sk02+BzvmjwP5CTWOpfPFBWq0dAgTQPsJCyNE8kovo3shL+ruivnBcJ
P0sYjP5vamQT9RNgoK8AaAO/B8chqUJF6pGnC1g1an2o6AmrrywzDFn5EaMhZmCmpgYhj46BpHpU
8RK5ccyzT/i/W4DhEmUrejgYCfffgESOFAcwCz2QsMKcQyRyjVzSwC/4s6xhtfDlJgTSPSYtCpLE
4gdS85zgAUAVYa+yeXUzGMLU8aqZnjeb1uQDt/kI/jZgKkgoUmKArbj8+9ljJKke46cq3UYfofVZ
o0ZqjRF7o2xPcRRkEj3AL8U1YLuqo3kVpzREawCkAXXRimQRl0UO1DuVenXdwWS1qpMMhvuTg9XX
P4M+ntpx9i0tTq2GOzTWMitTg+7BTVXPQDGlYL6I60A1SCQvSR7oUGViSdesyrwoC1KUwICreYPC
jzxI9jZV03xQnHq5WkgDMgJ2nYHoxKgoGtL2wKjZPFe9LmmJv2V1AVpJwTcgxSKuiQNfvf7haTiy
oKESpWEA4KQursgwFaQe4npLi18siznMxth7LmC2LAHhMKKEPsMmS1YKHOVoDEWJnIsLRpWz9fC4
M2L6kV0CT1CZ45W+0majKMlKgyIHk4BDSTI+0CG04kmjgYCOtVwqqSyzG+NiDJzJld4cOfof9PS0
SqVvBxbxVtmCuKNCPHvggKI19B51YWa8fQV8NweZCkLQ5uq3aIpFFn2CP0NRAWdV1Tx8Ll5V1OrF
42Qak1MDCLjdPRcXdQ2vs7qu6ufiNwSZkBSXW3SRtrsIGpD4xGBp53NCM3I8PwOMzJ70vocZLais
G4IlIBgFD2DLc8Tdj98D7GRFhwgGgxLufF3yLf/ausuTYCWp0mMkV16MR+vwty9RYoEiMa3Ac0Kf
V9ZJdIw+UGeoAD6p1cISkZL4U9FxKMyLh2QdmCOGav0C6AxiIUYeCyAtb3fHRzjvDL/VcQlOg7Yu
0Ac7jWcT4BygcHZ8BI3JF/qdkQtdHO8dAXTgMJx/+vB0ZGViBz4V+D7HR0VOYzx4KcpiTpOBRl/V
JT4O+Q98pzkBseRL/EvZG3r4t+NCkI9CdlJJAuJTaqcH9Oi/j4/SbCk1AghA88PFwwbA21hcoF1G
0LDzeDMRTnfqtRkRZqDzUVHuQS+NCxhL7bDJJkLPkMeGnuN0PFJORPSmTLPNTzBDAH7ZqTgNJxb/
R3o4UGrJtgumnqp2pgI7SrqIviPWYbp6oh71wsZbZxKehv7sCP84Kgr6dUZrwGbP9YvnzCfq60uR
x3OZKSgdRBL2DYhb/wNiluHBj3+0Pm4NsAD8Aw3wH+btkX01FBYQhHJol8Rraq+sskLhSJNhhi6G
p/iK/c/oXXYTACMfVTONFUtsZ4XsOkaX5GoHKNvBliIl+snyTGr1HvhBDFDnYBvq9bPYtFYXevyQ
eQsBjEYX5MKndljXUowz4IaXYjDQU8AKLWWdaY7A345eg7dYNnkwHYrBSSJONp/LwRA5VE0FyitU
rAvzwFA0KGCeBQo89+gC3fjsU3VJ6A+m2CcAFRBSR5HBxK1eg4GhoVIb8ImmJN2B6tho0U+odgNJ
ytYndKgUKg6O5vKKvbjop1WeZ6B7rqL/xsyBAmuATVrau8s7sPrwWCN+9mfZoKWTCXhWFoYDZpoD
LANoxlZjOMT57gqo87k5PUlAGZ98HRKNZkMaGDR8SJhsLXfHS1H4vYpQKUngeDZ1n8AlxUyPRscb
5W6N2igqTIKCg4v+6AeU9B9ZXcm/RteVuC7WGeVA/ufi4/vLv/7+4eP7V7+eX3z8/dcPr84+Xbx8
BoSmnI5rVwtwxDBSCRq0BnVG0Tn75hiVKUcSnJUCIn42EPgNLS94M6Eyu/uWFTTioQruok+EXzJ3
ygxWkjyM1+CfBgOzjkGvmQOixE08D+A1ox1poFjXsapt23+/sYhvQA12NVcTva2u8wBEFBgg9fzc
oY68T6JnPyIUKr4/WTOTzLMySNhihYZlYBKtRXjqm7hsNPBW5OAbucgQJF4XJYxdonIeAG1/uvj5
zbsWsxBbDj6X8Pni3avWRxD5Yii+4BwspmQq2e1gOQ5okhCA3NcApg8Zk4V4IZ6K//wHBnwBDy42
B20XLa5n4OWRN5pjImfAK05WRC0Yf1w8QiTx9GIkvkzIa8EYhzlQ+Ys6w4HxIrMj+LbJjNMf2eIq
S1MT4Ij4OkaejsB3IXKqmOoVjaFYApF+WRO51QpR6i+V1A8Y9c5yeOSXoAII1T3KF1yRSRgasklF
N3kH4WjQ/aTjYBf4HKgn7ySfPEg/aQkoDQUlklDupyEv+g4qKgwiISVTUhpSSqQlGi4Z/ZxBJLAO
Bv1aaRCS0XzGVlN5FjAk270HvKKLrysAjqccCkW90Bg3wHC8xIA+8P/j1d+C84wWcOQDOYmiKDSD
8QM2k19G9Mka3zYQ3ElNT7Ll04Zs6l2i5TZQlPmWdbhS46zCLuHuFdDs0uBPqUdWx2TJ2vp4yF7C
0+rH77+HKLalTNvqVPk4WnG2lMKTrlixUQIeGWiItWneHR9Cv5q6Ow+YTwkfMgyT++opyuONxMes
XpWcMtxnNqPPJc44+lyeQMzKs+8DrsugvSDyyi2QBtmUZkkz45HLApPr1lzfxNJmkO4H/cAA2wHg
wcu9ugw1xIN2QipoL8lklzpDn3wVaZWx3lhjd6opdLR1oDwOEec6Vb9aprC4EDDdHjTUcS1l9PXU
yo+RjsU4lcamr3vcQR8VbJgRF2tm6LuXh81PkglZg6FexslXtvmdYQGAUPvc4AFSRclJNagkEM7L
8aYwua/jIw527RsBKx+U8YLrNM/+MsDp0S8+PtKBidu0nRMDY9SoCh/nwtzElx0KkxiiNStmQTq5
eJ01qDPw+jNgU0A6rJo7//UvpLO8NeN6nAXTSoTQqy2R7YWIwXS/g5/HR41cZokQD/HNJxjjEh+p
CGarViOnZLWSupqG1OfC1XjykNpFv0EQ4nRWnwsIgOoUY5acp4f2ON1rCjGELoCJs8tPYokYoycI
aLx1vY4xn2oXVl19YbLx1O+vvmTwAfNcLgoN2gDnXCKEHjjcGyxhIhL7aEgtyctY0xRqeYifd4BP
WAiP1Z28r+woMfnbLntJrhWmumS5B5nClgc5pYwVMVsgmWVbXBmM9LofUHCXhfvljV6qh1tGhsVt
gczZ6cG8pDjJDWKdJJvJeWabpo5Z2jppN0qztdNRbuLQzxPqhKlKFuaUKqN6GKY50I5eZg1mO3IT
pHAhLfqA/5GhzSF08IwtOW6q2eWsWDIJP2JFe0X58kNZwKc2Bwh8khNMhLBzeCqub9+o0t5I6CJf
9Lqqz1nX1QyQqrVQWiBE61HmFQ70nUZ9Xt3+KlEAETUkNBTzeWyHHsurLD/YCOC/JBZCwXAa88uq
vtgsa80mpiEO/ol1AHbA9tTO8tlZmVIy/XYHC1jOrg0NECvROYYQwQD3X8AycdFG+OfZbb5D6ubV
tyC7IVTnMmK6Rh8qiPthAGCIv4OWoo+YtZhasb4V5HEFJkPtchSAUBp9yJZ3XkH0URBF8+h9noNK
D0o10dB7dwF+IzmWmH4BUVM12+iS/4cPMgEyFk3Q5dfoLFVBOWDm8TOc8vG8Cok1x/NqNC0mKtf8
NFRZFzKcvw+R+SHyLdiLT2g2yvYhFhtMiGn5uHj/WrmPV3UWz4zf2G53efHLm/P3b9+/U61xbJXI
2pNMS8WJ/Lx5+nRgoTEm+OhqC1ynk5cuG7Jko4miPCYqtvc3gCjd1qo+vyWiF1QUcgtGo2P7lb+h
Zkr79F+dJWv8ZdgiL7View2PoVJnzHCEzxywUVyXMTBfBkT6CAPAfzgioRgwt6RqEzo8TRSowT5U
xG3guOskYo0YXEYX82wROEECcl6nN0KYun0V6zeINpgdvwe+307E2ZlkXupk8HMngS/Ba02mnC1O
0yjA+ZjJk1hmbPYREdhjRAESEw6lMkKtMt7Q7BP8RnN8Z+iCSB8J/k5/gF1BhuAVsQyaFBtqIfFS
zaM4yUs3uEkjsi2AfTdDgMT+r5N0wFkeIj1HcUfMBmZ0etTjozpuipJz65rbN0RIP6Iyk2omCQAu
QxNij1A8EoNoAH+5sRmSOHwM7dFFTT10/pyVBpuKOnJpqbOJ0MXSNQ9FHzJpcunSxx1SO2YjVRjp
o4Ps0kHuVIq8TVNuOzFr1fLC+NtLuZ5lwz+WPdOeHodIYtVHGo7niWBWMjvkbeCL0FZQoB3mTKIz
KUEGozcSTEuhA6I2bXXdBAjJXizMoKckUUZysuBGv5bggM63GHiFZtkMgpqeIHzKvxXZ8rkT1ih/
VUZvC9kYeFRhbRMgh+ZzwismIp+pUWkoHqE0nY4oXAIgechgphsfzR490j/TSPl9BrP6jYp2dCvy
qd1G+AKBN42snh2vHcJp9O1a3Ebm3GE3UrA4ibaSFtEkWZ9cS3L+/h248QY93HpDXnbVxLSZC/yh
eZEUWLZeZk3BdXaMdW6mFcSY1+APLz36KnKUDjUY0WYeVKz0itJcvw8sqn2G0SP2i1DpSQ/+1c33
S4QSCStb5cRBcW9hD3DxC8cZJS2iyq2rQtGSchhTHTRIRo/edKF2meKevRTs7lWNuVrcfJHQfkHw
ZnhHBm0vPLrH7snoGCQmZYz21IkHF+gpDUw5WZGjWFh6gN8XscMrlbBKyloWC3BOKmU6e8iYMB0D
myVrSqMtkuhtVc1Wy6AMu5rKGktKmBsd05R3iryJZtwBCLLCglUAm68WTCPpKB+NpDE04K9BoY2z
V6Pup3shP8yuMarTvkglXN+IS2w02VqvpjKAQ7/QGn/4+t134sEaNCSrkBCf1xjwgOcfULYXaWKQ
T6kp5K83pZleRfeEL8o+iofdOFFRM8tK35/DTnYbAaqIm3g+UwObFggyve+Z0qG5dgZQ98NM42bS
Wz480h8tql3/pvHMJ+szx78adZll8y1M8tDLHT+kbG2hrMeuPaMZgmft67sJ252UE8ldEG3BRvmP
naaXWLG9T8Ozuo6392n4S7z0mv0j26pWBzqeT+Ny3wSK+fmLyueSg/A+72XDULTkXGcSG89ftKGh
dayNV36XU37IJ+91yUGyjCcOEmykq+Or18V1AYEYN/W9dQKVdf+bMsVqu93pzmYvLzBFvcANZlVN
RqGTMhp6W9O1M8B7zqmHOWIAGn1ht494Edi4FYOpIe/RVE90j6a4t4mSEIbK7D1g7iAUNkdh9hPc
toU56xFm023kKAex8Ru46QxuRx5I9K/WOFgjOtDmsokPDUMKt7dNmuXxau6Dygzb2r3kb79CE45L
xoqgaytc/Gm9WXA/jesA9RW884IcjLaM84+5pHGRToCtdStgbm2XgsqYOmCecTWxGoufjdfjGjaC
lFO5d8EqMy1jJgBwCNUy59JAbDNWY5kB3NKBW0b/KDD/Qs4nx2wIBrivxq4zc48li6SzoPaX/qUx
o2Bs0YBjrfxqXKGbMTJW2+Pfcg//cmRz2SwUZ3R3QW2it1Pj2So2CHSQZJCt3+zabI2hvB1e9wem
DP2Wv2KJ33IuefLvl9aRP3v3qg2EHsQFw7zbHRLDfXTdHCQr+1oOXTsAtSbHLCsedsneFo2ZvDFe
FUFAWU2anFV8s6ZXvvQQ0NY6cJM7g0nXY2C/Eog7d6l7MW9s4IITzAxg2VzJBhhfisLasqE9mFT3
mK2xrepFWqDdHNv7K9dawPMt272M7Kx7pGY9cQIgJ6pyfqmdcWoziySPmgNox6F2JFTHwkWvlDpf
3Zl3fYFsmxdAo1omREfVd7vdNEy+Ya/w9arcl4px7M9RJVyM5ptJq21XBjpdsM3Ego3Eysuu90/J
KJdEyhaP89K4HQ7e+r52NZy2Snr/rt2lVUFjaXl2oXZca3JUPSQi6yB5QwT7OVywA6+kKjO3KIen
wZzqItYWIdYuM32Cq7opR/RD5T/wJFdezecVnhOIKfzd0kssRYYRFeNw14FOIWs/hD0SgoIcHfzh
uJ2pMC1DYZua0rUmAo8+Tied9GytXTyTSzCTHZlemF7kEXWWylUw9jVplg94BE76Ksi3Qe22d9qj
lq4o96uJe3gJVY/vS65NRJVYwxD8DHOGfcLZ4jnmOl1jYFPo7CUwOTDjGayjC7W3AdUIppWWdbWo
1FmN0u584CJyAewzv4m3Ekt9jT61RAciFfDtJFvdTrJ1xEWTvaneUM246/UMBTiO19meYJc/2Yj3
gYoYpYkZA27Tv4f2qGmZsGxCP3pi6Z6B94xJiRfiEQ7OAuQPeONxYh1RQdxBFT7DYksv1qOdyHRk
yylmf1ot55n6uC7ANPfzLbagry//r36WV9TYVwHwhIsbDBk8h/atRpwtcRrR2HgosDW2xoHFF78Y
dosrvp5v1Z+okw7FW8DgtB4wzqzq13iEqWn1ED5+5lobxdFm97yPPuM8HUDAgYVqR0sn/5W7pNfY
WeKBFd5zgfuX5ljwrtrb3EvruS5V1XWjKBVnM3NaVVIJFlVWTNuqyEHFumlWg2c7y7ac5dUv6iyp
ajp87OvPA+oWNX43njPJv6BS6dGh+K6OMpmEd7hOXf9ljwNv/XuvqmeLzta7ORy03aWTVbjmodws
XK1Qt+ldZxuivOTClD8siSGz0X1qwqw/O8q2Ntr2PoVfYBo80daq+T4aRINHeWmSzB4vtRiD9yS5
6hlfDO0On9u6OZTwHAoz2U7pQOeIy372y8veQOwjSaENRwEPrrCKv4mnuHAtyS1Bjt7CM3EKftho
RRF6aftW7KzaGEQpKx1kw72znDWYxmdq3iUO7dBdLYbidRfK6QEIp73QuboSRxwXk0nklEd7QWqV
6rgc141i+5IMv/Gh3UOQUJ7/IByXwAseYpJpX7BNueLJHUE0fvc8Uw2WghcP0bn55TYcPxUHshoX
/3yLnpH/8t3FP/djajzRbt3tJvrXELr+e+f6zXvcMXCfWkSg1lg3k+pGEMo3351LMG298P+wq6Zk
lfYFOrKKz8Zfa8Xr9wilf4mXuDSbUfHg8Aj9j2yruKYHuEOAHczmNJ0sjnGBu8WCHqV/KC2zpitV
OCMzNG49nfo7/lNZGzUg5WsUI3PmxlPhyq9d9XGGm43wK0HEICPLkDhRD+c5OaO7E0aYgvgTCaO7
zHa+dpJFWqTX+N5Xu70M6dmfb+D/e7D/zsWPeCFWe7JUDsgrk4lqg96SoD3VutZgri7bV7e7bxdT
wburwz4O0T3gG/Zxqn/fkl5r1h2VD77UxKZgwUFitDmeEZvNs/qareizjk3ij+Onk6FOwXq2qCPf
GGRSCiz7/8r0qdG+Od23L+edb765lmFhkKbA6OVZ2853P9A24ejS04touF9vWBO4cQ3YURNqrMPQ
8d87nmiuXFE3p8Ln5K7byfVugOhqGr4nAbpFnP/SaFAqPXY1OjKN1cDAE0s3I6P3dDA/WJwBMnH4
37DomhYJ76woxN8gAJTskD5+psXsaEkFZYkupP4qHotnXmyg3ZCL+bxY4hVn1u+oPlROKUCNZqMD
UhuhLVd7aoYgRaWlJ+4DqmhBsmtJVjyE+cLePSvt7PCecpiJzG12DPeaLJYANB2AMfViE4a0i8XY
2GTREhuuhO4+305e1p1inOzPzlLGf9X4e4a1n9c4m5F4H+OtSbGZnUTH+wI8E991dpzq4RvXj7S8
dwuxoAoAsxu1SwFG29k8p5pMr1EGTYOHmgsvpKzotpPf7dED3i9F8vm+VjuUsCPfN0Gb8xPaxxo6
WQ7Hl71X6YGz1nxUFre+uUWG5yLtGmJv7wttfTlQwWkrdJ1ZbJEcBoXRnE1R+LDjPd97E/0920ty
4xkxUyvnSGcQ1a5vtTc1TzmPeOd2FP3C9Ywp3we9Dyf8nOSCPgXceHvYS6GviDA5UQy5MHsw8SBy
ZLfgLafte1yA4KfRqSO/hY7JabjxqJg8GkQPBxNd1VG3U9rLLFGz4w76F5u/RbfXWTNcAoXRi6CL
KXfB6ex0KLAuJOiKRb54ky9O4n0i/s037e0pezdIfCvVKEPrUs0R2l1ri5t39Y6n9tRAd5ZdknbB
RftIWpMooPjqAuP3PPVS86ZCwhvfjG1mj6W7gcIZ+o5hOOTp7KyYmE0ac28r3lx7JQ+6pXhoYPbN
Y8ueDBr1GzgXlw7ugk3thEfAeCsvl3fiZsqVnU0hGzzJhxWfqwzvBSywPV7AtcLzdOp2uUaUWUHX
tqkrMEvcga0ueeRb1owHOwB+xZsBgGXxP+Ba/I8YdzDat4nHgxqQdjW3xFF+qiLQT7EsMItu3Kcr
RqizW/rvZx+1DZmyNlcKXV3hCFHg11XVZOdTcLKgOwWP42eU8taPmMQCMf58emqSkQ9opyQdfU+m
Nm3YeuvuWCVJ9L5p583/cN8y8tVWqyxnO/E9RZv7jvnIhdpNDR3oSOEhZTEbitIpXTvHEG97tyCX
ygFTBo0mLrU8pL5L3TqRhmdVaGs0njrHy7xO3AscYJbQZRPaI3/68NS5TWrm3KJTOxdh8UrHs5lD
BvOqRQA3OmZSzTrEs53szjO9J1zblBrvVtm4XpKqiusz1LfePWK2ym7UJJ0M7p7jsmoUo3H/uzbD
thFVGA81ymTybt+FZuju4aHXnhOvNjCU7iFgrtbjy76Njd7AX1teJNjIj1m+D5TlyjmO6HghdIM0
6DHnYi3iNRsNPsBr1yb0i5uyPSZdy1JhPE+CwBEVI9HdCm/PDMrfLHmjgun71XLQ1xbrIJn93X5r
4QSKZjnIDbh3qLfcrD/aKakM551T0UfFHIOkUVB5KGiNjVgPwDOmyl94bGPD3NlYUHU2FuTk0q37
CsMVH6kZFxNV+7xzy8W991zwQbi+XRdXbgHyas++C16oPpA1cRfc41h39l0c7fr2O4KIMl7M5uyy
7TJbEmPrcVPuobH5aonsxw3wrRMuHNwCYtgvWPfA371isFYdCVm1iySkuSFT3etCOuTCkZ1DfN/k
0etMBecUcCO3m/5SVculrVfaaiUXDBjE5d1H2XqzJRohzpVbemtYdwW2uMjYSlostdt3tKUH7WBJ
PLQjB4ROa3MBIPoxX7kOqA5l4iBfx/xeF/NRH33lOr99mXNplrd1BcooKlAq5zRswyVLGzbfL8rF
nXpOaOvFp67otSRvT/1dwbXwNtXhRjof54uDOO8REVjhPWSkL+UBPckq35pznyr57VVi9vQkU+3c
fonPjjpgW97SAL2TtM9gmBNc+45H9xzZKvcc2aKxCeulc2bruVhgRYevO6QEnznateiU2n16Lzqa
9j41NLqHw/pyEmWrwW0J6gapo6NWylTlSxHN+Ms06+Vv5b7oEiY98SbN7q2pe1SC9BWwU/9EyC2V
lU9FFw8meBtVKytFvplzRExddoRt+JYL2tCQdN2Vni0NHvM5koNpoCBxE2HEaZz2CRYO6fpkateD
DxedPdhwz9bbLbC3ji5IvTl2rtfV0XD7koXuAUQ63u7eiluY+bwDrbt9TKG0YhG2ld/GGuAK7O/G
PQdS4v2l/QdCeJmF1eT7KdZauJPZ8O6gIA85MVtnVZhxe8CMJ5G+vVwJin4zRBuujrDT7kzaWpw6
l9rgYW19DRLuZDK3J9k88RQDg2mqQEhdgvAIfVfs7tvb27kzg0Ayt2akBtx7bQPW95vgSN22Yav6
NQc/RthLltyq9x2+FYARaNcc3G13ry0pydQ4wggbzaHZgx5eOi1MocGBWn/rkUQ3jPX6YBcbR08d
yk+B5tP0lvE4NOR0b+jdaW7Aa7e4nELdyLWlOwWL0j13q71k2n0TleIF/vqCvwAd+iUwtH5LhoOv
BaaPku50e+G8/KJeqsRILwMpdndudJ5aduerPFx2pzdD/6aMEylONgPcnFLiH5jyxwmXb6eRe/dN
AA389xsLnwKl9HT/OwOJvv3MhUW9U7kOi2nOMzstwu7gKnjWw5+7VQJ+vmPYc7qnHfvhZWgve6lv
k9rLRN8P76WPHrYUj8of1bIvLYNan1IrKnOiMiaUlVF3FOvKE57URO2HNSx95fP/AlBLAwQUAAAA
CACve5ldfpkJUr4GAAAbEQAAHgAAAHplcm9zM19iYWNrbG9nX3NlYWwxOTlfdGVzdC5nb6VXW1Pb
OBR+Jr9C9Uw6MhgHUui2tHkASktbtukQZh+WYTKOLRMV23IlOTTQ/Pc9R5Kda6fs7kMmsqRz/85F
ZRTfRbeM5BEvWi2el0JqQltb3miqmfJgEctpqUVHjaPu4UvcSHONf8KclpEed1KeMVzghtKSF7fm
DBhoWJslz5nX8lutToecCqVJPI5kFGsm+UOkuSiIKLLpEYkzoVgSEHFfsIRkIo4y8k1UsoB/xW5z
VmgVEPYDSJGVgqOYkahISGKEWV6D8+NdUJZIFo9ZfKcIL8hI6DHJooKpkHwRZAw0Ik0JMOITQxW2
0qqIyRXwOQGnZOJ2wKJs//XrU1FOUWeqybYzKbzyyWNrKxWSDAOSyihnihz1iIwK8OX1DS/0Y3fv
4FVAXu2/7s7w7pYOL6uCgvPCQQku0tSS+UAPcteZb22VkQR7ka9Q4QemWTGh3t9nl/3Bi+HJ8enn
i/6H4eDs+AJ0HF72+1eej1QJl+AhR/XnHXxesbyklllAvAe1q6xhu5aAp3D9WY8UPLNyQdX3kY4y
ysz5zHBlKZPI8ZLlYsKOs4wCZ3OuZIzSahCEnwQvqNHCgyMrQzmV+iUrBlpIRuHo6dLNpR5R4alk
kWYnVXzHNPVGnv/mCdQjkUxRuIE0GFACD3p9g5/UA9+PMWoJokXIhMSi0Oh2DyLzyjDBMHNksPcG
/t+6eMN6Z8cJvTMOaEKbUi8BJTrtvYPECwhvH+53DSc0ZBhYW2wMvlaagnPAlIDcBQRVha+oLDMe
G1h2BGSJ3oW0YlEOl/KovLY5dmP/Hr1YVKCy9I4WVKDcn607Z8U71j2oFN/ZJ72es6zTJT9/Lm/V
9JKVLpIqxJKh4ffJ5idmC923fJeiCryALPzC7gcug5HvXs2y1gmchj4h7Qlp70zAUhYgnWM4q/W/
ELdw02rVayfGjz1LABovkMw2oAerC30SZpSN0n/E6ypiIP6LcAEI5I0bxyxKBkxOWEINCn4NI7/B
0JPCOmpEyEbEJUKdgvA94Ffolwc0YwVF1PkbuEPkntmkOfteAXuLzpG/KpaDpFWnl1KItNHgLyj0
6ZRqWbE1L6IUczvsf6b+qlMDYs8+KlVBtfxfQcUSBYEdBjYJQTPXBi44lHeIMHg/yhR7eqAnkWz6
EtR9x+49yKlPXfcCM6CpnKAzrePxnP0oGWR3gpos5PX1i64pTo8NlrDJzPuLMcPpBFqmIbJGVT2v
jsxc2A6kcKj4A1tOeNemw/NIfZUs5T9oCjABNT2ncMfbcatzcI6Q03dc7ngdMBbaBnn+fJHDoEoX
OYQP38ZeA5LRvBtdAg7RN3S5V1jHI7G/oXyslIka43VFqH14bRjcICTMpBIOqhz+6Mhdb6LUI1Bd
WZHQ+TyRujv1pLHBZzXmMF1qQh8yu7uCDa9gEM+8yjQvMwbVyAwuUcaSBieQyktc5mhar25Oo6G7
PDTZiAcY4PmXQQQsvHoYCTbgbpNYBBdUTFeqcPWWHJhFU6wc/krJFieckRDZI1xrd00xN3UX1hCz
vVkdMqVxstw8GixVOXNxt53strVnOBlxNRjWE6CJZY0NVwzqgQenk0Ym4HYVbyiuQRzUwj8ODzf0
ynXI1ZirmxFoo3AsQhNxhvMJPbcVAIYMGKQDgnNv+K6SppU3KWEKgyRLd90J6CbNyGcov4h7WstO
zYTpsLtUaigoDWbUXgnD0F/2i7t7FsVjmio3cKZke4EHlPUqJXYo8gmTEpze+MGwmVfLK2e3Tdza
m4ZDQJ7Lja6EyUEDIAmrN2YLzCHZqhxJVpN5jRxhc4bKIWrs8D+O1JjkXOWRjseev8bfUTrdv0qY
Xum6znWA/xUOat7SBXrAi9gwl3q5SIGNmD81Q8C3qfk1gJoYrxcASAaT7jicltNeW8F8WnKW4OYE
m6pdLyS+SR94QpXhqbnpcr+0PbjeWNZP/kIh0Fsu06Fv6jIJjZs+Q7ugG8hFaQuXfHOruXTJKrXp
0vosKE1WNIF1M6H83Tg491evDa9MyTXM0dnwPsqyZedJo4mZIA2Ohjgk/carwNW4Vi67dsks/BwY
jtjtmq1Nzp9XrfmjyiBzEwg3t7+mN81ge9aatewjdvFxQbbNAAtQhxeG69r2oeHSPSCxnpasOcqZ
jtafGVDbtsXoG6TnWaEljIGmRpjI2behCkfslhf9kvoIH8PKTX+whqftwDxhqB0o4TWA/gGomeET
EghGQ5xJ8Wa/xHKpHrEFH63NqWjq6oDgEhE+Aywx4BG3o8JY5DnXHw1jmLFH5p1ltDNmW3shtpU+
FUXCUfIjiJi1/gFQSwECFAMUAAAACACve5ld0rHqQrkFAAClCgAACQAAAAAAAAAAAAAAgAEAAAAA
UkVBRE1FLm1kUEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAAAoAAAAAAAAAAAAAAIAB4AUAAGJ1
aWxkLmV4aXRQSwECFAMUAAAACACve5ldAAAAAAIAAAAAAAAACQAAAAAAAAAAAAAAgAEMBgAAYnVp
bGQudHh0UEsBAhQDFAAAAAgAr3uZXRZHhgfbAAAAhQEAAA8AAAAAAAAAAAAAAIABNQYAAGZpeHR1
cmVzLnNoYTI1NlBLAQIUAxQAAAAIAK97mV0SzUp+BAAAAAIAAAAUAAAAAAAAAAAAAACAAT0HAABp
ZGVudGl0eS11cGRhdGUuZXhpdFBLAQIUAxQAAAAIAK97mV0OwB5wKwMAAGAgAAATAAAAAAAAAAAA
AACAAXMHAABpZGVudGl0eS11cGRhdGUudHh0UEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAABsA
AAAAAAAAAAAAAIABzwoAAG5hcnJvdy1pZGVudGl0eS11cGRhdGUuZXhpdFBLAQIUAxQAAAAIAK97
mV0zfFNmJwMAAGAgAAAaAAAAAAAAAAAAAACAAQwLAABuYXJyb3ctaWRlbnRpdHktdXBkYXRlLnR4
dFBLAQIUAxQAAAAIAK97mV0SzUp+BAAAAAIAAAARAAAAAAAAAAAAAACAAWsOAABuYXRpdmUtYnVp
bGQuZXhpdFBLAQIUAxQAAAAIAK97mV0AAAAAAgAAAAAAAAAQAAAAAAAAAAAAAACAAZ4OAABuYXRp
dmUtYnVpbGQudHh0UEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAABEAAAAAAAAAAAAAAIABzg4A
AG5hdGl2ZS1wYW5lbC5leGl0UEsBAhQDFAAAAAgAr3uZXfuYUA6IBQAASS8AABAAAAAAAAAAAAAA
AIABAQ8AAG5hdGl2ZS1wYW5lbC50eHRQSwECFAMUAAAACACve5ldkips5KgJAABxGwAADAAAAAAA
AAAAAAAAgAG3FAAAbmF0aXZlLnBhdGNoUEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAAAoAAAAA
AAAAAAAAAIABiR4AAHBhbmVsLmV4aXRQSwECFAMUAAAACACve5ldeiiF6ygDAADkGAAACQAAAAAA
AAAAAAAAgAG1HgAAcGFuZWwudHh0UEsBAhQDFAAAAAgAr3uZXRLNSn4EAAAAAgAAAA8AAAAAAAAA
AAAAAIABBCIAAHJhY2UtYnVpbGQuZXhpdFBLAQIUAxQAAAAIAK97mV0AAAAAAgAAAAAAAAAOAAAA
AAAAAAAAAACAATUiAAByYWNlLWJ1aWxkLnR4dFBLAQIUAxQAAAAIAK97mV0SzUp+BAAAAAIAAAAP
AAAAAAAAAAAAAACAAWMiAAByYWNlLXBhbmVsLmV4aXRQSwECFAMUAAAACACve5ldb54xV64BAADc
BwAADgAAAAAAAAAAAAAAgAGUIgAAcmFjZS1wYW5lbC50eHRQSwECFAMUAAAACACve5ldUuWnC0IA
AABBAAAACgAAAAAAAAAAAAAAgAFuJAAAcmVwbGF5LnR4dFBLAQIUAxQAAAAIAK97mV0AAAAAAgAA
AAAAAAAOAAAAAAAAAAAAAACAAdgkAABzb3VyY2UtbWFwLnR4dFBLAQIUAxQAAAAIAK97mV1+vq0j
OQcAAN8UAAAnAAAAAAAAAAAAAACAAQYlAAB6ZXJvczNfYmFja2xvZ19kZXgyNTdfcmVmZXJlbmNl
X3Rlc3QuZ29QSwECFAMUAAAACACve5ldyuF/xnkEAACfCwAAIgAAAAAAAAAAAAAAgAGELAAAemVy
b3MzX2JhY2tsb2dfZGV4MjU3X3ZpZXdfdGVzdC5nb1BLAQIUAxQAAAAIAK97mV1y7e8MAwUAALcL
AAAkAAAAAAAAAAAAAACAAT0xAAB6ZXJvczNfYmFja2xvZ19kZXgyNTlfbmF0aXZlX3Rlc3QuZ29Q
SwECFAMUAAAACACve5ldXN0sPQkJAADtHAAAIwAAAAAAAAAAAAAAgAGCNgAAemVyb3MzX2JhY2ts
b2dfZGV4MjU5X3N0b2NrX3Rlc3QuZ29QSwECFAMUAAAACACve5ldVghTlFcGAAC/EAAAHQAAAAAA
AAAAAAAAgAHMPwAAemVyb3MzX2JhY2tsb2dfZGV4MjU5X3Rlc3QuZ29QSwECFAMUAAAACACve5ld
UoUo3gIgAACKagAAHwAAAAAAAAAAAAAAgAFeRgAAemVyb3MzX2JhY2tsb2dfaWRlbnRpdHlfdGVz
dC5nb1BLAQIUAxQAAAAIAK97mV1+mQlSvgYAABsRAAAeAAAAAAAAAAAAAACAAZ1mAAB6ZXJvczNf
YmFja2xvZ19zZWFsMTk5X3Rlc3QuZ29QSwUGAAAAABwAHAAsBwAAl20AAAAA
```
