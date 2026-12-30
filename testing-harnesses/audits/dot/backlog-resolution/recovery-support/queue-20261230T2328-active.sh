#!/usr/bin/env bash
set -uo pipefail
cd /tmp/zs-resume
run(){ local n=$1;shift;test ! -f "studies/$n/out/qualification.exit"||return 0;for st in build panel producer-update race-build race;do if test -f "studies/$n/out/$st.exit" && test "$(cat "studies/$n/out/$st.exit")" != 0;then echo "Preserve explicit failed $n $st";return 0;fi;done;bash "$@" || echo "Candidate $n unfinished/failed; preserve evidence and continue";}
run 4112 recovery-support/run-4112-native-fasta-wide-range-reference.sh
run 4110 recovery-support/run-4110-after-4099-native-csi-bed.sh
run 4113 recovery-support/run-4113-after-4099-native-tabix-buffer-reference.sh
run 4114 recovery-support/run-4114-native-fasta-record-codec.sh
run 4115 recovery-support/run-4115-after-4114-native-fasta-record-view.sh
run 4116 recovery-support/run-4116-native-price-job-reference.sh
run 4118 recovery-support/run-4118-after-4110-native-tabix-buffer.sh
run 4119 recovery-support/run-4119-after-4115-native-fasta-file-view.sh
run 4120 recovery-support/run-4120-after-4119-native-fasta-import.sh
run 4129 recovery-support/run-4129-after-4119-native-fasta-import.sh
run 4122 recovery-support/run-4122-after-4119-native-fai.sh
run 4125 recovery-support/run-4125-after-4120-native-composite-tar.sh
run 4126 recovery-support/run-4126-native-gzip-ir-reference.sh
run 4127 recovery-support/run-4127-native-paced-compiled.sh
run 4131 recovery-support/run-4131-after-4127-native-compiled-apply.sh
run 4135 recovery-support/run-4135-after-4129-native-short-scale.sh
run 4128 recovery-support/run-4128-after-4125-native-gzip-source.sh
run 4130 recovery-support/run-4130-after-4128-native-gzip-ranges.sh
run 4136 recovery-support/run-4136-after-4129-native-compact-layout.sh
run 4138 recovery-support/run-4138-after-4129-native-shared-reader.sh
run 4139 recovery-support/run-4139-after-4129-native-proof-buffers.sh
run 4140 recovery-support/run-4140-after-4129-native-grouped-record-reference.sh
run 4142 recovery-support/run-4142-native-exact-fastq-block.sh
if test "$(cat studies/4142/out/qualification.exit 2>/dev/null)" = 0; then run 4143 recovery-support/run-4143-after-4142-native-fastq-file.sh; fi
run 4149 recovery-support/run-4149-after-4138-native-generation-holdout.sh
run 4148 recovery-support/run-4148-native-glb-accessors.sh
run 4150 recovery-support/run-4150-after-4125-native-glb-family-reference.sh
run 4152 recovery-support/run-4152-native-meshopt-index-sequence.sh
run 4153 recovery-support/run-4153-native-meshopt-triangles.sh
run 4156 recovery-support/run-4156-after-4128-native-gzip-ranges.sh
run 4157 recovery-support/run-4157-after-4148-native-glb-sparse-scale.sh
run 4154 recovery-support/run-4154-after-4136-native-grouped-fasta.sh
run 4158 recovery-support/run-4158-native-meshopt-attributes.sh
run 4160 recovery-support/run-4160-native-meshopt-attribute-recipe.sh
run 4161 recovery-support/run-4161-native-meshopt-postfilters.sh
if test "$(cat studies/4160/out/qualification.exit 2>/dev/null)" = 0; then run 4163 recovery-support/run-4163-after-4160-native-meshopt-recipe-view.sh; fi
if test "$(cat studies/4156/out/qualification.exit 2>/dev/null)" = 0; then run 4164 recovery-support/run-4164-after-4156-native-gzip-narrow-source.sh; fi
run 4166 recovery-support/run-4166-native-cbor-wire.sh
if test "$(cat studies/4166/out/qualification.exit 2>/dev/null)" = 0; then run 4167 recovery-support/run-4167-after-4166-native-cbor-compact.sh; fi
if test "$(cat studies/4166/out/qualification.exit 2>/dev/null)" = 0; then run 4168 recovery-support/run-4168-after-4166-native-cbor-roots.sh; fi
run 4170 recovery-support/run-4170-after-4136-native-grouped-fasta.sh
if test "$(cat studies/4168/out/qualification.exit 2>/dev/null)" = 0; then run 4169 recovery-support/run-4169-after-4168-native-cbor-root-depth.sh; fi
run 4173 recovery-support/run-4173-after-4125-native-arrow-partition-reference.sh
run 4174 recovery-support/run-4174-after-4125-native-composite-compact.sh
run 4175 recovery-support/run-4175-after-4125-native-composite-family.sh
if test "$(cat studies/4161/out/qualification.exit 2>/dev/null)" = 0; then run 4177 recovery-support/run-4177-after-4161-native-meshopt-quaternion-rounding.sh; fi
run 4179 recovery-support/run-4179-native-fits-physical.sh
if test "$(cat studies/4179/out/qualification.exit 2>/dev/null)" = 0; then run 4181 recovery-support/run-4181-after-4179-native-fits-binary.sh; fi
run 4183 recovery-support/run-4183-native-fits-rice.sh
run 4187 recovery-support/run-4187-native-fits-gzip-tile.sh
if test "$(cat studies/4181/out/qualification.exit 2>/dev/null)" = 0; then run 4190 recovery-support/run-4190-after-4181-native-fits-tile-directory.sh; fi
if test "$(cat studies/4187/out/qualification.exit 2>/dev/null)" = 0; then run 4192 recovery-support/run-4192-after-4187-native-fits-float-gzip-reference.sh; fi
run 4195 recovery-support/run-4195-after-4128-native-fits-gzip-recipe-reference.sh
if test "$(cat studies/4143/out/qualification.exit 2>/dev/null)" = 0; then run 4197 recovery-support/run-4197-after-4143-native-fastq-record-projection.sh; fi
run 4204 recovery-support/run-4204-native-exact-key-page.sh
if test "$(cat studies/4170/out/qualification.exit 2>/dev/null)" = 0; then run 4205 recovery-support/run-4205-after-4170-native-fasta-history-reference.sh; fi

run 4206 recovery-support/run-4206-native-auth-index-trace-reference.sh

if test "$(cat studies/4197/out/qualification.exit 2>/dev/null)" = 0; then run 4208 recovery-support/run-4208-after-4197-native-fastq-record-batch.sh; fi

if test "$(cat studies/4204/out/qualification.exit 2>/dev/null)" = 0; then run 4209 recovery-support/run-4209-after-4204-native-key-page-packing-reference.sh; fi

if test "$(cat studies/4163/out/qualification.exit 2>/dev/null)" = 0; then run 4210 recovery-support/run-4210-after-4163-native-meshopt-wire-batch.sh; fi

if test "$(cat studies/4204/out/qualification.exit 2>/dev/null)" = 0; then run 4214 recovery-support/run-4214-after-4204-native-key-template-scratch.sh; fi

run 4217 recovery-support/run-4217-native-las-physical.sh

if test "$(cat studies/4217/out/qualification.exit 2>/dev/null)" = 0; then run 4220 recovery-support/run-4220-after-4217-native-copc-physical.sh; fi

if test "$(cat studies/4217/out/qualification.exit 2>/dev/null)" = 0; then run 4224 recovery-support/run-4224-after-4217-native-las-point-query.sh; fi

if test "$(cat studies/4195/out/qualification.exit 2>/dev/null)" = 0; then run 4225 recovery-support/run-4225-after-4128-native-fits-shared-gzip-reference.sh; fi

run 4227 recovery-support/run-4227-native-quiescent-recovery-plan.sh

if test "$(cat studies/4224/out/qualification.exit 2>/dev/null)" = 0; then run 4229 recovery-support/run-4229-after-4224-native-las-occupancy.sh; fi
if test "$(cat studies/4217/out/qualification.exit 2>/dev/null)" = 0; then run 4231 recovery-support/run-4231-after-4217-native-las-fields.sh; fi
if test "$(cat studies/4217/out/qualification.exit 2>/dev/null)" = 0; then run 4234 recovery-support/run-4234-after-4217-native-las-extra.sh; fi
if test "$(cat studies/4217/out/qualification.exit 2>/dev/null)" = 0; then run 4236 recovery-support/run-4236-after-4217-native-laz-layers.sh; fi
if test "$(cat studies/4217/out/qualification.exit 2>/dev/null)" = 0; then run 4238 recovery-support/run-4238-after-4217-native-laz-table.sh; fi
run 4240 recovery-support/run-4240-4245-4256-shared-owner-reference.sh
if test "$(cat studies/4238/out/qualification.exit 2>/dev/null)" = 0; then run 4242 recovery-support/run-4242-after-4238-native-laz-encoder.sh; fi
if test "$(cat studies/4242/out/qualification.exit 2>/dev/null)" = 0; then run 4244 recovery-support/run-4244-after-4242-native-laz-compose.sh; fi
run 4245 recovery-support/run-4240-4245-4256-shared-owner-reference.sh
run 4248 recovery-support/run-4248-after-4181-native-fits-numeric.sh
if test "$(cat studies/4248/out/qualification.exit 2>/dev/null)" = 0; then run 4253 recovery-support/run-4253-after-4248-native-fits-projection.sh; fi
run 4256 recovery-support/run-4240-4245-4256-shared-owner-reference.sh
run 4259 recovery-support/run-4259-after-4181-native-fits-text-schema.sh
if test "$(cat studies/4238/out/qualification.exit 2>/dev/null)" = 0; then run 4261 recovery-support/run-4261-after-4238-native-laz-eof.sh; fi
if test "$(cat studies/4236/out/qualification.exit 2>/dev/null)" = 0; then run 4262 recovery-support/run-4262-after-4236-native-laz-layer-eof.sh; fi
run 4264 recovery-support/run-4264-after-4217-native-las-waveform.sh
if test "$(cat studies/4264/out/qualification.exit 2>/dev/null)" = 0; then run 4266 recovery-support/run-4266-after-4264-native-las-wave-batch.sh; fi
run 4281 recovery-support/run-4281-native-fits-plio.sh
if test "$(cat studies/4190/out/qualification.exit 2>/dev/null)" = 0; then run 4272 recovery-support/run-4272-after-4190-native-fits-alternative-reference.sh; fi
run 4279 recovery-support/run-4279-native-fits-hcompress.sh
run 4285 recovery-support/run-4285-after-4181-native-fits-compressed-table.sh
if test "$(cat studies/4285/out/qualification.exit 2>/dev/null)" = 0; then run 4291 recovery-support/run-4291-after-4285-native-fits-vla-directory.sh; fi
if test "$(cat studies/4291/out/qualification.exit 2>/dev/null)" = 0; then run 4292 recovery-support/run-4292-after-4291-native-fits-vla-decode.sh; fi
run 4309 recovery-support/run-4309-native-dicom-large.sh
run 4302 recovery-support/run-4302-native-dicom-rle.sh
run 4305 recovery-support/run-4305-native-dicom-deflate.sh
run 4310 recovery-support/run-4310-native-dicom-carrier-reference.sh
run 4313 recovery-support/run-4313-native-jpegls.sh
if test "$(cat studies/4313/out/qualification.exit 2>/dev/null)" = 0; then run 4315 recovery-support/run-4315-after-4313-native-jpegls-encode.sh; fi
if test "$(cat studies/4315/out/qualification.exit 2>/dev/null)" = 0; then run 4319 recovery-support/run-4319-after-4315-native-jpegls-carrier.sh; fi
if test "$(cat studies/4315/out/qualification.exit 2>/dev/null)" = 0; then run 4322 recovery-support/run-4322-after-4315-native-jpegls-defaults.sh; fi
if test "$(cat studies/4302/out/qualification.exit 2>/dev/null)" = 0; then run 4324 recovery-support/run-4324-after-4302-native-dicom-rle-recipe.sh; fi
run 4329 recovery-support/run-4329-native-miniseed3-physical.sh
if test "$(cat studies/4329/out/qualification.exit 2>/dev/null)" = 0; then run 4330 recovery-support/run-4330-after-4329-native-miniseed3-samples.sh; fi
if test "$(cat studies/4329/out/qualification.exit 2>/dev/null)" = 0; then run 4332 recovery-support/run-4332-after-4329-native-miniseed3-nominal.sh; fi
if test "$(cat studies/4330/out/qualification.exit 2>/dev/null)" = 0; then run 4335 recovery-support/run-4335-after-4330-native-miniseed3-steim-recipe.sh; fi
run 4338 recovery-support/run-4338-native-miniseed2-physical.sh
if test "$(cat studies/4338/out/qualification.exit 2>/dev/null)" = 0; then run 4342 recovery-support/run-4342-after-4338-native-miniseed2-legacy.sh; fi
if test "$(cat studies/4338/out/qualification.exit 2>/dev/null)" = 0; then run 4343 recovery-support/run-4343-after-4338-native-miniseed2-samples.sh; fi
if test "$(cat studies/4332/out/qualification.exit 2>/dev/null)" = 0; then run 4347 recovery-support/run-4347-after-4332-native-miniseed3-index.sh; fi
run 4349 recovery-support/run-4349-native-tess-grouped-reference.sh
if test "$(cat studies/4329/out/qualification.exit 2>/dev/null)" = 0; then run 4351 recovery-support/run-4351-after-4329-native-miniseed3-directory.sh; fi
if test "$(cat studies/4347/out/qualification.exit 2>/dev/null)" = 0; then run 4361 recovery-support/run-4361-after-4347-native-miniseed3-adaptive.sh; fi
if test "$(cat studies/4279/out/qualification.exit 2>/dev/null)" = 0; then run 4364 recovery-support/run-4364-after-4279-native-hcompress-encode.sh; fi
if test "$(cat studies/4281/out/qualification.exit 2>/dev/null)" = 0; then run 4366 recovery-support/run-4366-after-4281-native-plio-encode.sh; fi
if test "$(cat studies/4190/out/qualification.exit 2>/dev/null)" = 0; then run 4372 recovery-support/run-4372-after-4190-native-fits-region.sh; fi
run 4377 recovery-support/run-4377-native-grib-physical.sh
run 4379 recovery-support/run-4379-native-grib-simple.sh
run 4385 recovery-support/run-4385-native-grib-complex.sh
if test "$(cat studies/4377/out/qualification.exit 2>/dev/null)" = 0; then run 4394 recovery-support/run-4394-after-4377-native-grib-product.sh; fi
if test "$(cat studies/4394/out/qualification.exit 2>/dev/null)" = 0; then run 4396 recovery-support/run-4396-after-4394-native-grib-index.sh; fi
if test "$(cat studies/4385/out/qualification.exit 2>/dev/null)" = 0; then run 4399 recovery-support/run-4399-after-4385-native-grib-pages.sh; fi
if test "$(cat studies/4399/out/qualification.exit 2>/dev/null)" = 0; then run 4401 recovery-support/run-4401-after-4399-native-grib-spatial-pages.sh; fi
run 4406 recovery-support/run-4406-native-grib-bitmap.sh
run 4414 recovery-support/run-4414-native-aec.sh
if test "$(cat studies/4414/out/qualification.exit 2>/dev/null)" = 0; then run 4417 recovery-support/run-4417-after-4414-native-aec-profile.sh; fi
run 4420 recovery-support/run-4420-native-grib-png.sh
run 4423 recovery-support/run-4423-after-4128-native-png-recipe-reference.sh
run 4429 recovery-support/run-4429-native-jpeg2000-physical.sh
if test "$(cat studies/4429/out/qualification.exit 2>/dev/null)" = 0; then run 4432 recovery-support/run-4432-after-4429-native-jpeg2000-tile-view.sh; fi
if test "$(cat studies/4432/out/qualification.exit 2>/dev/null)" = 0; then run 4434 recovery-support/run-4434-after-4432-native-jpeg2000-grid-view.sh; fi
if test "$(cat studies/4429/out/qualification.exit 2>/dev/null)" = 0; then run 4436 recovery-support/run-4436-after-4429-native-jpeg2000-packets.sh; fi
if test "$(cat studies/4436/out/qualification.exit 2>/dev/null)" = 0; then run 4438 recovery-support/run-4438-after-4436-native-jpeg2000-reduced.sh; fi
if test "$(cat studies/4438/out/qualification.exit 2>/dev/null)" = 0; then run 4440 recovery-support/run-4440-after-4438-native-jpeg2000-reduced-image.sh; fi
if test "$(cat studies/4414/out/qualification.exit 2>/dev/null)" = 0; then run 4442 recovery-support/run-4442-after-4414-native-aec-rsi.sh; fi
if test "$(cat studies/4417/out/qualification.exit 2>/dev/null)" = 0; then run 4445 recovery-support/run-4445-after-4417-native-hdf5-szip.sh; fi
if test "$(cat studies/4445/out/qualification.exit 2>/dev/null)" = 0; then run 4450 recovery-support/run-4450-after-4445-native-szip-recipe.sh; fi
if test "$(cat studies/4445/out/qualification.exit 2>/dev/null)" = 0; then run 4453 recovery-support/run-4453-after-4445-native-szip64.sh; fi
run 4460 recovery-support/run-4460-native-hdf5-legacy-directory.sh
if test "$(cat studies/4460/out/qualification.exit 2>/dev/null)" = 0; then bash recovery-support/run-4467-race-resource-retry.sh || echo "4467 exact resource-only retry unfinished; preserve evidence"; fi
if test "$(cat studies/4467/out/qualification.exit 2>/dev/null)" = 0; then run 4470 recovery-support/run-4470-after-4467-native-hdf5-btree2.sh; fi
if test "$(cat studies/4470/out/qualification.exit 2>/dev/null)" = 0; then run 4473 recovery-support/run-4473-after-4470-native-hdf5-ea.sh; fi
if test "$(cat studies/4473/out/qualification.exit 2>/dev/null)" = 0; then run 4476 recovery-support/run-4476-after-4473-native-hdf5-group-path.sh; fi
if test "$(cat studies/4476/out/qualification.exit 2>/dev/null)" = 0; then run 4479 recovery-support/run-4479-after-4476-native-hdf5-dense-index.sh; fi
if test "$(cat studies/4460/out/qualification.exit 2>/dev/null)" = 0; then run 4483 recovery-support/run-4483-after-4460-native-hdf5-receipt.sh; fi
if test "$(cat studies/4479/out/qualification.exit 2>/dev/null)" = 0; then run 4486 recovery-support/run-4486-after-4479-native-hdf5-generic-filters.sh; fi
if test "$(cat studies/4486/out/qualification.exit 2>/dev/null)" = 0; then run 4488 recovery-support/run-4488-after-4486-native-hdf5-standard-filters.sh; fi
if test "$(cat studies/4488/out/qualification.exit 2>/dev/null)" = 0; then run 4492 recovery-support/run-4492-after-4488-native-hdf5-integer-scale.sh; fi
if test "$(cat studies/4486/out/qualification.exit 2>/dev/null)" = 0; then run 4498 recovery-support/run-4498-after-4486-native-hdf5-historical-layout.sh; fi
if test "$(cat studies/4492/out/qualification.exit 2>/dev/null)" = 0; then run 4501 recovery-support/run-4501-after-4492-native-hdf5-nbit.sh; fi
if test "$(cat studies/4501/out/qualification.exit 2>/dev/null)" = 0; then run 4504 recovery-support/run-4504-after-4501-native-hdf5-recursive-nbit.sh; fi
if test "$(cat studies/4492/out/qualification.exit 2>/dev/null)" = 0; then run 4507 recovery-support/run-4507-after-4492-native-hdf5-explicit-scale.sh; fi
if test "$(cat studies/4473/out/qualification.exit 2>/dev/null)" = 0; then run 4510 recovery-support/run-4510-after-4473-native-hdf5-userblock.sh; fi
if test "$(cat studies/4510/out/qualification.exit 2>/dev/null)" = 0; then run 4513 recovery-support/run-4513-after-4510-native-hdf5-width4.sh; fi
if test "$(cat studies/4467/out/qualification.exit 2>/dev/null)" = 0; then run 4521 recovery-support/run-4521-after-4467-native-hdf5-dense-physical.sh; fi
if test "$(cat studies/4513/out/qualification.exit 2>/dev/null)" = 0; then run 4524 recovery-support/run-4524-after-4513-native-hdf5-mixed-width.sh; fi
if test "$(cat studies/4521/out/qualification.exit 2>/dev/null)" = 0; then run 4527 recovery-support/run-4527-after-4521-native-hdf5-external-bound.sh; fi
if test "$(cat studies/4527/out/qualification.exit 2>/dev/null)" = 0; then run 4528 recovery-support/run-4528-after-4527-native-hdf5-external-compose.sh; fi
if test "$(cat studies/4521/out/qualification.exit 2>/dev/null)" = 0; then run 4531 recovery-support/run-4531-after-4521-native-hdf5-vlen.sh; fi
if test "$(cat studies/4531/out/qualification.exit 2>/dev/null)" = 0; then run 4535 recovery-support/run-4535-after-4531-native-hdf5-ragged.sh; fi
if test "$(cat studies/4535/out/qualification.exit 2>/dev/null)" = 0; then run 4538 recovery-support/run-4538-after-4535-native-hdf5-ragged-coalesced.sh; fi
run 4546 recovery-support/run-4546-native-ntfs-selected.sh
if test "$(cat studies/4546/out/qualification.exit 2>/dev/null)" = 0; then run 4549 recovery-support/run-4549-after-4546-native-ntfs-root-index.sh; fi
if test "$(cat studies/4549/out/qualification.exit 2>/dev/null)" = 0; then run 4552 recovery-support/run-4552-after-4549-native-ntfs-attribute-list.sh; fi
if test "$(cat studies/4552/out/qualification.exit 2>/dev/null)" = 0; then run 4556 recovery-support/run-4556-after-4552-native-ntfs-tree.sh; fi
run 4561 recovery-support/run-4561-native-apfs-checkpoints.sh
if test "$(cat studies/4561/out/qualification.exit 2>/dev/null)" = 0; then run 4562 recovery-support/run-4562-after-4561-native-apfs-leaf.sh; fi
if test "$(cat studies/4562/out/qualification.exit 2>/dev/null)" = 0; then run 4565 recovery-support/run-4565-after-4562-native-apfs-historical.sh; fi
run 4569 recovery-support/run-4569-native-f2fs-selected.sh
if test "$(cat studies/4569/out/qualification.exit 2>/dev/null)" = 0; then run 4571 recovery-support/run-4571-after-4569-native-f2fs-tree.sh; fi
if test "$(cat studies/4571/out/qualification.exit 2>/dev/null)" = 0; then run 4573 recovery-support/run-4573-after-4571-native-f2fs-plan.sh; fi
if test "$(cat studies/4573/out/qualification.exit 2>/dev/null)" = 0; then run 4574 recovery-support/run-4574-after-4573-native-f2fs-import.sh; fi
if test "$(cat studies/4569/out/qualification.exit 2>/dev/null)" = 0; then run 4577 recovery-support/run-4577-after-4569-native-f2fs-indirect.sh; fi
if test "$(cat studies/4565/out/qualification.exit 2>/dev/null)" = 0; then run 4579 recovery-support/run-4579-after-4565-native-apfs-import.sh; fi
if test "$(cat studies/4556/out/qualification.exit 2>/dev/null)" = 0; then run 4581 recovery-support/run-4581-after-4556-native-ntfs-stream-catalog.sh; fi
if test "$(cat studies/4581/out/qualification.exit 2>/dev/null)" = 0; then run 4582 recovery-support/run-4582-after-4581-native-ntfs-import.sh; fi
run 4586 recovery-support/run-4586-native-hfsplus-directory.sh
if test "$(cat studies/4586/out/qualification.exit 2>/dev/null)" = 0; then run 4593 recovery-support/run-4593-after-4586-hfsplus-partitions-reference.sh; fi
run 4595 recovery-support/run-4595-native-apple-sparseimage.sh
run 4596 recovery-support/run-4596-native-udif-directory.sh
if test "$(cat studies/4596/out/qualification.exit 2>/dev/null)" = 0; then run 4598 recovery-support/run-4598-after-4596-native-udif-view.sh; fi
if test "$(cat studies/4598/out/qualification.exit 2>/dev/null)" = 0 && test "$(cat studies/4586/out/qualification.exit 2>/dev/null)" = 0; then run 4599 recovery-support/run-4599-after-4598-4586-native-nested-hfs-reference.sh; fi
run 4603 recovery-support/run-4603-native-xfs-directory.sh
if test "$(cat studies/4603/out/qualification.exit 2>/dev/null)" = 0; then run 4608 recovery-support/run-4608-after-4603-native-xfs-block-leaf.sh; fi
if test "$(cat studies/4608/out/qualification.exit 2>/dev/null)" = 0; then run 4612 recovery-support/run-4612-after-4608-native-xfs-node-dir.sh; fi
if test "$(cat studies/4612/out/qualification.exit 2>/dev/null)" = 0; then run 4613 recovery-support/run-4613-after-4612-native-xfs-import.sh; fi
run 4617 recovery-support/run-4617-native-ufs-directory.sh
if test "$(cat studies/4617/out/qualification.exit 2>/dev/null)" = 0; then run 4622 recovery-support/run-4622-after-4617-native-ufs-indirect.sh; fi
if test "$(cat studies/4622/out/qualification.exit 2>/dev/null)" = 0; then run 4624 recovery-support/run-4624-after-4622-native-ufs-import.sh; fi
if test "$(cat studies/4622/out/qualification.exit 2>/dev/null)" = 0; then run 4628 recovery-support/run-4628-after-4622-native-ufs-endian.sh; fi
run 4633 recovery-support/run-4633-native-btrfs-physical.sh
if test "$(cat studies/4633/out/qualification.exit 2>/dev/null)" = 0; then run 4635 recovery-support/run-4635-after-4633-native-btrfs-data.sh; fi
if test "$(cat studies/4633/out/qualification.exit 2>/dev/null)" = 0; then run 4639 recovery-support/run-4639-after-4633-native-btrfs-subvolumes.sh; fi
if test "$(cat studies/4635/out/qualification.exit 2>/dev/null)" = 0; then run 4644 recovery-support/run-4644-after-4635-native-btrfs-sparse-conversion.sh; fi
if test "$(cat studies/4633/out/qualification.exit 2>/dev/null)" = 0; then run 4645 recovery-support/run-4645-after-4633-native-btrfs-namespace.sh; fi
if test "$(cat studies/4644/out/qualification.exit 2>/dev/null)" = 0 && test "$(cat studies/4645/out/qualification.exit 2>/dev/null)" = 0; then run 4646 recovery-support/run-4646-after-4644-4645-native-btrfs-import.sh; fi
if test "$(cat studies/4635/out/qualification.exit 2>/dev/null)" = 0 && test "$(cat studies/4639/out/qualification.exit 2>/dev/null)" = 0; then run 4649 recovery-support/run-4649-after-4635-4639-native-btrfs-root-scoped-views.sh; fi
run 4652 recovery-support/run-4652-native-btrfs-send-v1-directory.sh
if test "$(cat studies/4652/out/qualification.exit 2>/dev/null)" = 0; then run 4654 recovery-support/run-4654-after-4652-native-btrfs-send-file-catalog.sh; fi
if test "$(cat studies/4652/out/qualification.exit 2>/dev/null)" = 0; then run 4655 recovery-support/run-4655-after-4652-native-btrfs-send-demo-reference.sh; fi
if test "$(cat studies/4652/out/qualification.exit 2>/dev/null)" = 0; then run 4657 recovery-support/run-4657-after-4652-native-btrfs-send-linear-replay.sh; fi
if test "$(cat studies/4652/out/qualification.exit 2>/dev/null)" = 0; then run 4660 recovery-support/run-4660-after-4652-native-btrfs-send-v2-directory.sh; fi
if test "$(cat studies/4660/out/qualification.exit 2>/dev/null)" = 0; then run 4661 recovery-support/run-4661-after-4660-native-btrfs-send-v2-projection.sh; fi
run 4667 recovery-support/run-4667-native-zfs-send-directory.sh
if test "$(cat studies/4667/out/qualification.exit 2>/dev/null)" = 0; then run 4668 recovery-support/run-4668-after-4667-native-zfs-send-byrefs.sh; fi
if test "$(cat studies/4668/out/qualification.exit 2>/dev/null)" = 0; then run 4670 recovery-support/run-4670-after-4668-native-zfs-redup-stream.sh; fi
if test "$(cat studies/4670/out/qualification.exit 2>/dev/null)" = 0; then run 4672 recovery-support/run-4672-after-4670-native-zfs-redup-view.sh; fi
if test "$(cat studies/4667/out/qualification.exit 2>/dev/null)" = 0; then run 4675 recovery-support/run-4675-after-4667-native-zfs-send-write-projection.sh; fi
run 4683 recovery-support/run-4683-native-refs-block-unit-receipts.sh
run 4685 recovery-support/run-4685-native-refs-ministore-payload.sh
run 4691 recovery-support/run-4691-native-lmdb-current-directory.sh
if test "$(cat studies/4691/out/qualification.exit 2>/dev/null)" = 0; then run 4693 recovery-support/run-4693-after-4691-native-lmdb-point-view.sh; fi
if test "$(cat studies/4693/out/qualification.exit 2>/dev/null)" = 0; then run 4695 recovery-support/run-4695-after-4693-native-lmdb-value-range.sh; fi
if test "$(cat studies/4691/out/qualification.exit 2>/dev/null)" = 0; then run 4697 recovery-support/run-4697-after-4691-native-lmdb-stream-dir.sh; fi
if test "$(cat studies/4693/out/qualification.exit 2>/dev/null)" = 0; then run 4699 recovery-support/run-4699-after-4693-native-lmdb-named-reverse.sh; fi
run 4705 recovery-support/run-4705-native-leveldb-log-receipt.sh
if test "$(cat studies/4705/out/qualification.exit 2>/dev/null)" = 0; then run 4706 recovery-support/run-4706-after-4705-native-leveldb-catalog.sh; fi
if test "$(cat studies/4706/out/qualification.exit 2>/dev/null)" = 0; then run 4709 recovery-support/run-4709-after-4706-native-leveldb-current-set.sh; fi
if test "$(cat studies/4709/out/qualification.exit 2>/dev/null)" = 0; then run 4710 recovery-support/run-4710-after-4709-native-leveldb-visible.sh; fi
if test "$(cat studies/4706/out/qualification.exit 2>/dev/null)" = 0; then run 4713 recovery-support/run-4713-after-4706-native-leveldb-wal-range.sh; fi
if test "$(cat studies/4710/out/qualification.exit 2>/dev/null)" = 0; then run 4715 recovery-support/run-4715-after-4710-native-leveldb-point.sh; fi
run 4719 recovery-support/run-4719-native-duckdb-plain-directory.sh
run 4723 recovery-support/run-4723-native-duckdb-bitpacking-range.sh
run 4726 recovery-support/run-4726-native-duckdb-dict-fsst-range.sh
run 4729 recovery-support/run-4729-native-duckdb-alp-range.sh
run 4733 recovery-support/run-4733-native-duckdb-chunk-economics-reference.sh
run 4736 recovery-support/run-4736-native-duckdb-rle-range.sh

if test "$(cat studies/4719/out/qualification.exit 2>/dev/null)" = 0; then run 4741 recovery-support/run-4741-after-4719-native-duckdb-metadata-stream.sh; fi

if test "$(cat studies/4741/out/qualification.exit 2>/dev/null)" = 0; then run 4743 recovery-support/run-4743-after-4741-native-duckdb-catalog-prefix.sh; fi

if test "$(cat studies/4743/out/qualification.exit 2>/dev/null)" = 0; then run 4745 recovery-support/run-4745-after-4743-native-duckdb-table-geometry.sh; fi

if test "$(cat studies/4745/out/qualification.exit 2>/dev/null)" = 0; then run 4747 recovery-support/run-4747-after-4745-native-duckdb-column-geometry.sh; fi

if test "$(cat studies/4747/out/qualification.exit 2>/dev/null)" = 0; then run 4749 recovery-support/run-4749-after-4747-native-duckdb-physical-segment.sh; fi

if test "$(cat studies/4749/out/qualification.exit 2>/dev/null)" = 0; then run 4751 recovery-support/run-4751-after-4749-native-duckdb-resolved-segment.sh; fi

if test "$(cat studies/4745/out/qualification.exit 2>/dev/null)" = 0; then run 4755 recovery-support/run-4755-after-4745-native-duckdb-delete-receipt.sh; fi

if test "$(cat studies/4747/out/qualification.exit 2>/dev/null)" = 0; then run 4760 recovery-support/run-4760-after-4747-native-duckdb-virtual-constant.sh; fi

run 4763 recovery-support/run-4763-native-duckdb-roaring-range.sh

if test "$(cat studies/4760/out/qualification.exit 2>/dev/null)" = 0; then run 4764 recovery-support/run-4764-after-4760-native-duckdb-validity-constants.sh; fi

if test "$(cat studies/4751/out/qualification.exit 2>/dev/null)" = 0; then run 4767 recovery-support/run-4767-after-4751-native-duckdb-projection-cache.sh; fi

if test "$(cat studies/4719/out/qualification.exit 2>/dev/null)" = 0; then run 4770 recovery-support/run-4770-after-4719-native-duckdb-shared-metadata.sh; fi

if test "$(cat studies/4743/out/qualification.exit 2>/dev/null)" = 0; then run 4775 recovery-support/run-4775-after-4743-native-duckdb-art-storage.sh; fi
if test "$(cat studies/4775/out/qualification.exit 2>/dev/null)" = 0; then run 4776 recovery-support/run-4776-after-4775-native-duckdb-art-point.sh; fi

if test "$(cat studies/4770/out/qualification.exit 2>/dev/null)" = 0; then run 4778 recovery-support/run-4778-after-4770-native-duckdb-shared-allocation.sh; fi

if test "$(cat studies/4775/out/qualification.exit 2>/dev/null)" = 0; then run 4781 recovery-support/run-4781-after-4775-native-duckdb-index-binding.sh; fi

if test "$(cat studies/4751/out/qualification.exit 2>/dev/null)" = 0; then run 4784 recovery-support/run-4784-after-4751-native-duckdb-legacy-fixed-roaring.sh; fi

if test "$(cat studies/4776/out/qualification.exit 2>/dev/null)" = 0; then run 4788 recovery-support/run-4788-after-4776-native-duckdb-art-rows.sh; fi

if test "$(cat studies/4788/out/qualification.exit 2>/dev/null)" = 0; then run 4790 recovery-support/run-4790-after-4788-native-duckdb-art-range.sh; fi

run 4794 recovery-support/run-4794-native-postgres-page-directory.sh
if test "$(cat studies/4794/out/qualification.exit 2>/dev/null)" = 0; then run 4795 recovery-support/run-4795-after-4794-native-postgres-heap-directory.sh; fi

if test "$(cat studies/4794/out/qualification.exit 2>/dev/null)" = 0; then run 4797 recovery-support/run-4797-after-4794-native-postgres-btree-range.sh; fi
if test "$(cat studies/4795/out/qualification.exit 2>/dev/null)" = 0; then run 4799 recovery-support/run-4799-after-4795-native-postgres-toast-range.sh; fi
run 4802 recovery-support/run-4802-native-postgres-pglz-range.sh
run 4803 recovery-support/run-4803-native-postgres-lz4-value.sh
if test "$(cat studies/4799/out/qualification.exit 2>/dev/null)" = 0; then run 4804 recovery-support/run-4804-after-4799-native-postgres-stored-datum.sh; fi
if test "$(cat studies/4794/out/qualification.exit 2>/dev/null)" = 0; then run 4807 recovery-support/run-4807-after-4794-native-postgres-visibility-map.sh; fi
run 4816 recovery-support/run-4816-native-postgres-xd-envelope-reference.sh
if test "$(cat studies/4794/out/qualification.exit 2>/dev/null)" = 0; then run 4819 recovery-support/run-4819-after-4794-native-postgres-freespace-map.sh; fi
if test "$(cat studies/4819/out/qualification.exit 2>/dev/null)" = 0; then run 4821 recovery-support/run-4821-after-4819-native-postgres-freespace-select.sh; fi
run 4824 recovery-support/run-4824-native-postgres-control-receipt.sh
run 4827 recovery-support/run-4827-native-postgres-relation-map.sh
run 4833 recovery-support/run-4833-native-postgres-wal-directory.sh
if test "$(cat studies/4833/out/qualification.exit 2>/dev/null)" = 0; then run 4835 recovery-support/run-4835-after-4833-native-postgres-wal-record.sh; fi
if test "$(cat studies/4835/out/qualification.exit 2>/dev/null)" = 0; then run 4837 recovery-support/run-4837-after-4835-native-postgres-wal-batch.sh; fi
if test "$(cat studies/4835/out/qualification.exit 2>/dev/null)" = 0; then run 4843 recovery-support/run-4843-after-4835-native-postgres-wal-cross-segment.sh; fi
if test "$(cat studies/4843/out/qualification.exit 2>/dev/null)" = 0; then run 4846 recovery-support/run-4846-after-4843-native-postgres-wal-walk.sh; fi
if test "$(cat studies/4846/out/qualification.exit 2>/dev/null)" = 0; then run 4848 recovery-support/run-4848-after-4846-native-postgres-wal-cached-walk.sh; fi
if test "$(cat studies/4794/out/qualification.exit 2>/dev/null)" = 0; then run 4851 recovery-support/run-4851-after-4794-native-postgres-page-profiles.sh; fi
if test "$(cat studies/4795/out/qualification.exit 2>/dev/null)" = 0; then run 4854 recovery-support/run-4854-after-4795-native-postgres-scalar-projection.sh; fi
if test "$(cat studies/4854/out/qualification.exit 2>/dev/null)" = 0; then run 4857 recovery-support/run-4857-after-4854-native-postgres-extended-scalars.sh; fi
if test "$(cat studies/4854/out/qualification.exit 2>/dev/null)" = 0; then run 4860 recovery-support/run-4860-after-4854-native-postgres-numeric-inline.sh; fi
if test "$(cat studies/4860/out/qualification.exit 2>/dev/null)" = 0; then run 4863 recovery-support/run-4863-after-4860-native-postgres-jsonb-inline.sh; fi
if test "$(cat studies/4863/out/qualification.exit 2>/dev/null)" = 0; then run 4865 recovery-support/run-4865-after-4863-native-postgres-jsonb-select.sh; fi
if test "$(cat studies/4854/out/qualification.exit 2>/dev/null)" = 0; then run 4868 recovery-support/run-4868-after-4854-native-postgres-array-inline.sh; fi
if test "$(cat studies/4854/out/qualification.exit 2>/dev/null)" = 0; then run 4872 recovery-support/run-4872-after-4854-native-postgres-aligned-varlena.sh; fi
if test "$(cat studies/4854/out/qualification.exit 2>/dev/null)" = 0; then run 4877 recovery-support/run-4877-after-4854-native-postgres-vector-inline.sh; fi
if test "$(cat studies/4877/out/qualification.exit 2>/dev/null)" = 0; then run 4880 recovery-support/run-4880-after-4877-native-postgres-hnsw-directory.sh; fi
if test "$(cat studies/4877/out/qualification.exit 2>/dev/null)" = 0; then run 4884 recovery-support/run-4884-after-4877-native-postgres-ivf-directory.sh; fi
if test "$(cat studies/4884/out/qualification.exit 2>/dev/null)" = 0; then run 4886 recovery-support/run-4886-after-4884-native-postgres-ivf-stream.sh; fi
if test "$(cat studies/4886/out/qualification.exit 2>/dev/null)" = 0; then run 4891 recovery-support/run-4891-after-4886-native-postgres-ivf-select.sh; fi
if test "$(cat studies/4891/out/qualification.exit 2>/dev/null)" = 0; then run 4893 recovery-support/run-4893-after-4891-native-postgres-ivf-rank.sh; fi
if test "$(cat studies/4880/out/qualification.exit 2>/dev/null)" = 0; then run 4895 recovery-support/run-4895-after-4880-native-postgres-hnsw-layers.sh; fi
if test "$(cat studies/4895/out/qualification.exit 2>/dev/null)" = 0; then run 4897 recovery-support/run-4897-after-4895-native-postgres-hnsw-beam.sh; fi
run 4906 recovery-support/run-4906-native-pgvector-zarr-reference.sh
if test "$(cat studies/4877/out/qualification.exit 2>/dev/null)" = 0; then run 4908 recovery-support/run-4908-after-4877-native-pgvector-array-plan.sh; fi
if test "$(cat studies/4908/out/qualification.exit 2>/dev/null)" = 0; then run 4909 recovery-support/run-4909-after-4908-native-pgvector-array-publish.sh; fi
if test "$(cat studies/4908/out/qualification.exit 2>/dev/null)" = 0; then run 4910 recovery-support/run-4910-after-4908-native-pgvector-array-lookup.sh; fi
if test "$(cat studies/4799/out/qualification.exit 2>/dev/null)" = 0; then run 4915 recovery-support/run-4915-after-4799-native-postgres-external-dense-vector.sh; fi
if test "$(cat studies/4799/out/qualification.exit 2>/dev/null)" = 0; then run 4917 recovery-support/run-4917-after-4799-native-postgres-external-sparse-vector.sh; fi
if test "$(cat studies/4917/out/qualification.exit 2>/dev/null)" = 0; then run 4918 recovery-support/run-4918-after-4917-native-paired-sparse-vector.sh; fi
if test "$(cat studies/4918/out/qualification.exit 2>/dev/null)" = 0; then run 4924 recovery-support/run-4924-after-4918-native-sparse-coordinate.sh; fi
run 4932 recovery-support/run-4932-native-sparse-coordinate-codecs.sh
run 4933 recovery-support/run-4933-native-sparse-float-row-archive.sh
if test "$(cat studies/4933/out/qualification.exit 2>/dev/null)" = 0; then run 4934 recovery-support/run-4934-after-4933-native-sparse-float-batch.sh; fi
if test "$(cat studies/4933/out/qualification.exit 2>/dev/null)" = 0; then run 4936 recovery-support/run-4936-after-4933-native-sparse-float-transpose.sh; fi
if test "$(cat studies/4933/out/qualification.exit 2>/dev/null)" = 0; then run 4937 recovery-support/run-4937-after-4933-native-external-sparse-transpose.sh; fi
if test "$(cat studies/4937/out/qualification.exit 2>/dev/null)" = 0; then run 4940 recovery-support/run-4940-after-4937-native-sparse-matrix-market.sh; fi
if test "$(cat studies/4940/out/qualification.exit 2>/dev/null)" = 0; then run 4943 recovery-support/run-4943-after-4940-native-sparse-mm-symmetry.sh; fi
if test "$(cat studies/4943/out/qualification.exit 2>/dev/null)" = 0; then run 4944 recovery-support/run-4944-after-4943-native-sparse-compact-mm.sh; fi
if test "$(cat studies/4934/out/qualification.exit 2>/dev/null)" = 0; then run 4949 recovery-support/run-4949-after-4934-native-triangle-tile-archive.sh; fi
run 4951 recovery-support/run-4951-native-ma13-signed-replay-pressure.sh
if test "$(cat studies/4951/out/reference.exit 2>/dev/null)" = 0; then run 4953 recovery-support/run-4953-native-ma13-paired-replay-admission.sh; fi
if test "$(cat studies/4953/out/reference.exit 2>/dev/null)" = 0 && test "$(cat studies/4953/out/acceptance-decision.txt 2>/dev/null)" = qualify; then run 4952 recovery-support/run-4952-native-ma13-bounded-victims.sh; fi
run 4954 recovery-support/run-4954-native-i003-manifest-digest-reference.sh
run 4960 recovery-support/run-4960-native-duckdb-mixed-geometry-reference.sh
if test "$(cat studies/4719/out/qualification.exit 2>/dev/null)" = 0 && test "$(cat studies/4733/out/qualification.exit 2>/dev/null)" = 0 && test "$(cat studies/4960/out/qualification.exit 2>/dev/null)" = 0 && test "$(cat studies/4960/out/policy-decision.txt 2>/dev/null)" = qualify; then run 4955 recovery-support/run-4955-after-4719-native-duckdb-tree-import.sh; fi

if test "$(cat studies/4736/out/qualification.exit 2>/dev/null)" = 0; then run 4956 recovery-support/run-4956-after-4736-duckdb-rle-immutable.sh; fi




if test "$(cat studies/4598/out/qualification.exit 2>/dev/null)" = 0; then run 4961 recovery-support/run-4961-after-4598-native-udif-bound-receipt.sh; fi
