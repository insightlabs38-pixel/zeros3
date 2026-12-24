# DF173 held-out plan, written 2026-12-24T17:05:38Z before any of these files was fetched

Candidate: zeros3.go blob fc0736da0cedfe0888cd924b9654c9b6c309bcb4 (codec 15). Pin: blob 2a7608a9. Nothing in the coder changes after this file; a
change makes the sets development data and is reported so. Development data were NOAA GHCN, MBTA GTFS, UCI household, covertype and PM2.5, vega
CSVs, loghub Apache, OpenStack and Zookeeper, NASA HTTP, two USGS lidar tiles, one TESS light curve, Natural Earth places, NYC and USGS JSON.
Files longer than 6 MB are cut to 6 MB from their middle third (text) or start (binary). A file that cannot be fetched is dropped and named.

- csv: UCI 275 bike sharing hour.csv; UCI 360 AirQualityUCI.csv; UCI 222 bank-full.csv; NOAA GSOD noaa-gsod-pds 2020/72503014732.csv and
  2020/72295023174.csv; Citi Bike tripdata JC-202401; OWID covid-19 cases_deaths full_data.csv; USGS NWIS daily or instantaneous values of
  site 01646500 (RDB, tabs); UCI 374 energydata_complete.csv
- log: loghub HPC, SSH, Mac, Proxifier, HealthApp, Linux
- json: data.sfgov.org wg3w-h783 (police incidents) and data.cityofchicago.org ijzp-q8t2 (crimes), 5000 rows each as served
- bin: USGS lidar AL_17Co_1_2020 and AK_Juneau_2012 root tiles, decoded to LAS; a Kepler long cadence light curve (MAST, FITS table); Natural
  Earth 10m geography_regions_points and geography_regions_elevation_points .shp; the two CH.BALST miniSEED files of obspy (fetched with dev, never opened)
- ctl: Go standard library sources as one tar; the lidar tiles compressed (LAZ); a JPEG and a PDF; vega flights parquet; a WAV or raw audio file; English prose
  (Project Gutenberg 2600)
- ver: four growing, slightly edited versions of the bike sharing and energy files (generated edits on authentic rows)

Expected, reported as they come: (1) csv packs 25% smaller or more, log and json 10%, bin 10%; (2) controls within 0.5% in bytes and 15% in maintenance CPU;
(3) maintenance CPU over csv, log and json no higher than the pin's; (4) every object read back exactly, verify -deep clean; (5) whole and ranged
reads of csv cost up to twice the pin's CPU. Two interleaved runs per arm (pin new new pin), nothing else running.

# Second held-out set, written 2026-12-24T17:20:51Z before its fetch

The first set (commit 28bb6431) read back exactly but maintenance took 16% more CPU on csv and 47% on ver: tables were coded in full before they lost to
the static block. The candidate now estimates first (zeros3.go blob 350865d46d04b5ca2ec2b8a9b619af41731e36ef). Of the first set's 781 records 5 changed, all of csv (+0.5%
of its bytes; an earlier version of this line, committed before the comparison had ended, said none). It is
development data for CPU from here on. The coder does not change after this.

- csv2: UCI 851 Steel_industry_data.csv; UCI 2 adult.data; Divvy 202401 trips; USGS all_month.csv earthquakes; NOAA GSOD 2019/72565003017.csv; UCI 501 one Beijing
  multi-site air quality station
- log2: loghub Hadoop (largest container logs, one file), Android_v1
- bin2: lidar AL_BlountCo_2010 root tile as LAS; TESS sector 1 light curve of the next target listed after 8195886
- ctl2: jquery and typescript lib .js of npm as they come; a Debian or conda binary package's ELF library; the Android archive itself
Expected: csv2 and log2 packs 25% smaller, controls equal; maintenance CPU of csv2, log2 at most 1.05 of the pin's, ctl2 1.10.

# Third set, written 2026-12-24T17:32:33Z before its fetch

The second set confirmed csv; log2 gained nothing and took 42% more CPU, because its packs keep a constructed reference (DF132), which shares more between
records than tables save in one. On the development logs that choice was priced wrongly: records alone were counted at DEFLATE's length. Tables are priced now
(commit after this file). The rest of the coder is as in the second freeze. The sets before count as development data for this decision.

- log3: loghub BGL; NASA HTTP log of July 1995; six 1 MB slices, one MB apart, of loghub HPC past what the first set used
Expected: packs no larger than those of the engine before the change (v2) and 15% smaller than the pin's.
