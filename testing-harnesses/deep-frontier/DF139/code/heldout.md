Chosen 2026-12-22 19:30Z from HEAD requests only, not fetched, before any codec tuning:
spk    naif.jpl.nasa.gov de440s.bsp (float64 Chebyshev ephemeris)
argo   data-argo.ifremer.fr dac/aoml/13857/13857_prof.nc (classic netCDF, BE float32)
eeg    physionet eegmmidb S001R01-R03.edf (int16, blocks per channel)
nifti  nifti.nimh.nih.gov zstat1.nii.gz, expanded
sift   ftp.irisa.fr siftsmall.tar.gz, expanded (fvecs)
minilm sentence-transformers/all-MiniLM-L6-v2 model.safetensors (float32)
traj   MDAnalysisTests sdist: binary DCD/TRR trajectories
cifar  cifar-10-binary (uint8 image planes)
controls: siftsmall.tar.gz itself, Go toolchain ELF, zoneinfo/JSON text, random

The first set ran on blob 05c065a1. siftsmall was unreachable: sift_query.fvecs of the same corpus (huggingface qbo-odp/sift1m) stood in.
Its SIFT rows showed a miss of the search, so the set counts as development data after that.

Second set, chosen 2026-12-22 21:58Z from HEAD requests only, not fetched, after the last engine change (blob 4f76d619); run once:
ptbdb     physionet ptbdb patient001/s0010_re.dat, patient002/s0015lre.dat (int16, 12 channels)
cape      elevation-tiles-prod skadi S34/S34E018.hgt.gz, expanded
fashion   fashion-mnist t10k-images-idx3-ubyte.gz, expanded (uint8 images)
qwen      Qwen/Qwen2.5-0.5B model.safetensors, bytes 400000000-440000000 (bfloat16)
las       laspy-2.7.0 sdist: its .las test files over 40 KB (lidar rows of mixed fields)
udel      psl.noaa.gov udel.airt.precip air.mon.mean.v501.nc, bytes 0-40000000 (as stored)
control   the laspy sdist itself, fashion-mnist .gz, Go's vet binary
