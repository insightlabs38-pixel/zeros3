#!/bin/bash
# devset.sh DIR: the development files (public, inert); mkcorp.py DIR OUT then expands them into one directory per family
cd $1; g() { curl -sfL -m 100 --retry 2 -o "$1" "$2" || echo "FAIL $1"; }
for i in $(seq 1 40); do r=$(printf %05d $i); g $r.dat https://physionet.org/files/ptb-xl/1.0.3/records500/00000/${r}_hr.dat; done
g mitdb100.dat https://physionet.org/files/mitdb/1.0.0/100.dat
for t in N37/N37W122 N46/N46E007; do g ${t#*/}.hgt.gz https://elevation-tiles-prod.s3.amazonaws.com/skadi/$t.hgt.gz; done
g air.nc https://downloads.psl.noaa.gov/Datasets/ncep.reanalysis.derived/surface/air.mon.mean.nc
g gpcp.nc https://downloads.psl.noaa.gov/Datasets/gpcp/precip.mon.mean.nc
g sst.nc https://downloads.psl.noaa.gov/Datasets/noaa.oisst.v2/sst.mnmean.nc
g wfpc.fits https://fits.gsfc.nasa.gov/samples/WFPC2u5780205r_c0fx.fits
g fos.fits https://fits.gsfc.nasa.gov/samples/FOSy19g0309t_c2f.fits
g yesno.tgz https://www.openslr.org/resources/1/waves_yesno.tar.gz
g pythia14.safetensors https://huggingface.co/EleutherAI/pythia-14m/resolve/main/model.safetensors
curl -sfL -r 60000000-76000000 -o smol.part https://huggingface.co/HuggingFaceTB/SmolLM2-135M/resolve/main/model.safetensors
curl -sfL -r 4000000-20000000 -o glove.part https://ann-benchmarks.com/glove-25-angular.hdf5
