
## binary: logical 48.5 MB, closed store 47.7 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 12.39 | 4.61 / 5.26 | 17.89 / 20.48 | 106 | 48.19 / 48.19 |
| create | archive gzip | 16.76 | 0.24 / 0.25 | 0.85 / 0.86 | 49 | 48.19 / 48.19 |
| create | bundles | 17.15 | 0.28 / 0.28 | 0.91 / 0.88 | 31 | 49.88 / 49.88 |
| create | restic | 16.42 | 3.41 / 2.97 | 3.35 / 2.87 | 124 | 91.09 / 91.13 |
| create | tar.xz -9 | 7.32 | 22.07 | 22.12 | 485 | 97.37 |
| create | tar.zst -19 --long | 8.16 | 17.99 | 17.99 | 214 | 98.22 |
| create | git bundle | 14.47 | 4.84 | 4.51 | 115 | 50.20 |
| verify | archive |  | 0.23 / 0.21 | 0.82 / 0.77 | 31 | 12.44 / 12.44 |
| verify | restic |  | 0.85 / 0.71 | 0.73 / 0.59 | 77 | 16.55 / 16.54 |
| inspect (bootstrap) | archive |  | 0.01 / 0.01 | 0.01 / 0.01 | 15 | 0.06 / 0.06 |
| restore all | archive |  | 0.82 / 0.70 | 1.01 / 0.89 | 54 | 14.84 / 14.84 |
| restore all | archive gzip |  | 0.43 / 0.45 | 0.56 / 0.56 | 54 | 19.90 / 20.15 |
| restore all | bundles |  | 0.25 / 0.25 | 0.39 / 0.39 | 48 | 97.28 / 97.28 |
| restore all | restic |  | 3.18 / 2.87 | 2.48 / 2.16 | 73 | 28.64 / 17.13 |
| restore all | tar.xz -9 |  | 0.56 | 0.61 | 48 | 56.21 |
| restore last | archive |  | 0.19 / 0.17 | 0.24 / 0.21 | 52 | 3.60 / 3.60 |
| restore last | archive gzip |  | 0.10 / 0.11 | 0.13 / 0.14 | 54 | 4.88 / 4.88 |
| restore last | bundles |  | 0.07 / 0.07 | 0.12 / 0.12 | 42 | 35.40 / 35.40 |
| restore last | python reader |  | 0.22 / 0.18 | 0.22 / 0.18 | 28 | 5.24 / 5.24 |
| restore last | restic |  | 0.81 / 0.81 | 0.64 / 0.63 | 72 | 8.51 / 4.28 |
| import into a new store | archive | 17.13 | 0.45 / 0.40 | 1.62 / 1.37 | 58 | 29.31 / 29.31 |
| import into a new store | bundles | 17.13 | 0.13 / 0.12 | 0.30 / 0.27 | 33 | 35.01 / 35.01 |

## adverse: logical 136.6 MB, closed store 51.5 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 51.34 | 0.14 / 0.14 | 0.38 / 0.35 | 47 | 52.42 / 52.42 |
| create | archive gzip | 51.34 | 0.12 / 0.12 | 0.26 / 0.29 | 60 | 52.42 / 52.42 |
| create | bundles | 51.29 | 0.17 / 0.16 | 0.38 / 0.36 | 38 | 55.85 / 55.85 |
| create | restic | 51.18 | 3.43 / 3.02 | 3.37 / 2.90 | 148 | 259.26 / 256.31 |
| create | tar.xz -9 | 49.36 | 54.75 | 54.93 | 675 | 273.28 |
| create | tar.zst -19 --long | 49.57 | 12.21 | 26.33 | 496 | 274.13 |
| verify | archive |  | 0.05 / 0.05 | 0.14 / 0.13 | 28 | 51.37 / 51.37 |
| verify | restic |  | 0.79 / 0.78 | 0.68 / 0.67 | 96 | 51.22 / 51.22 |
| inspect (bootstrap) | archive |  | 0.01 / 0.01 | 0.01 / 0.01 | 15 | 0.05 / 0.05 |
| restore all | archive |  | 0.31 / 0.32 | 0.61 / 0.62 | 87 | 153.11 / 151.04 |
| restore all | archive gzip |  | 0.31 / 0.31 | 0.62 / 0.62 | 83 | 152.04 / 155.15 |
| restore all | bundles |  | 0.33 / 0.33 | 0.58 / 0.59 | 60 | 339.43 / 339.43 |
| restore all | restic |  | 3.10 / 2.83 | 2.53 / 2.23 | 109 | 136.62 / 136.63 |
| restore all | tar.xz -9 |  | 1.25 | 1.35 | 66 | 186.03 |
| restore last | archive |  | 0.11 / 0.11 | 0.24 / 0.23 | 88 | 57.37 / 57.37 |
| restore last | archive gzip |  | 0.11 / 0.10 | 0.22 / 0.21 | 85 | 57.37 / 57.37 |
| restore last | bundles |  | 0.10 / 0.10 | 0.21 / 0.21 | 58 | 127.70 / 127.70 |
| restore last | python reader |  | 0.15 / 0.15 | 0.15 / 0.15 | 26 | 53.00 / 53.00 |
| restore last | restic |  | 0.77 / 0.72 | 0.65 / 0.60 | 109 | 51.20 / 51.20 |
| import into a new store | archive | 51.31 | 0.11 / 0.11 | 0.30 / 0.31 | 58 | 102.54 / 102.54 |
| import into a new store | bundles | 51.31 | 0.17 / 0.17 | 0.33 / 0.34 | 31 | 188.14 / 188.14 |

## tree: logical 81.1 MB, closed store 61.1 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 10.09 | 4.34 / 4.53 | 15.11 / 15.27 | 139 | 63.21 / 63.21 |
| create | archive gzip | 17.52 | 0.36 / 0.41 | 1.00 / 1.09 | 57 | 63.21 / 63.21 |
| create | bundles | 17.50 | 0.30 / 0.31 | 1.00 / 1.05 | 32 | 65.33 / 65.33 |
| create | restic | 19.10 | 3.31 / 2.80 | 3.75 / 3.27 | 123 | 129.18 / 130.28 |
| create | tar.xz -9 | 5.08 | 23.90 | 24.14 | 662 | 168.92 |
| create | tar.zst -19 --long | 5.17 | 14.47 | 22.29 | 329 | 169.77 |
| create | git bundle | 7.33 | 9.41 | 14.51 | 104 | 102.06 |
| verify | archive |  | 0.28 / 0.30 | 0.73 / 0.76 | 46 | 10.54 / 10.54 |
| verify | restic |  | 0.76 / 0.77 | 0.77 / 0.76 | 78 | 21.32 / 21.32 |
| inspect (bootstrap) | archive |  | 0.04 / 0.04 | 0.04 / 0.03 | 18 | 0.51 / 0.51 |
| restore all | archive |  | 1.31 / 1.30 | 1.86 / 1.86 | 52 | 29.11 / 29.11 |
| restore all | archive gzip |  | 0.89 / 0.89 | 1.31 / 1.30 | 55 | 43.47 / 43.47 |
| restore all | bundles |  | 0.52 / 0.52 | 0.81 / 0.84 | 50 | 119.74 / 119.64 |
| restore all | restic |  | 3.08 / 2.88 | 2.55 / 2.35 | 76 | 50.63 / 48.21 |
| restore all | tar.xz -9 |  | 0.44 | 0.56 | 65 | 92.88 |
| restore last | archive |  | 0.34 / 0.36 | 0.56 / 0.60 | 53 | 9.37 / 9.37 |
| restore last | archive gzip |  | 0.26 / 0.23 | 0.41 / 0.38 | 52 | 14.30 / 14.30 |
| restore last | bundles |  | 0.14 / 0.14 | 0.21 / 0.21 | 50 | 42.15 / 42.25 |
| restore last | python reader |  | 0.47 / 0.50 | 0.47 / 0.50 | 37 | 11.23 / 11.23 |
| restore last | restic |  | 0.77 / 0.68 | 0.66 / 0.56 | 75 | 18.44 / 17.29 |
| one small file | archive |  | 0.04 / 0.04 | 0.04 / 0.04 | 20 | 0.73 / 0.73 |
| one small file | archive gzip |  | 0.03 / 0.03 | 0.04 / 0.03 | 20 | 1.13 / 1.13 |
| one small file | bundles |  | 0.01 / 0.02 | 0.01 / 0.02 | 23 | 17.46 / 17.46 |
| one small file | restic |  | 0.63 / 0.62 | 0.45 / 0.44 | 75 | 0.26 / 0.26 |
| import into a new store | archive | 17.53 | 0.47 / 0.49 | 1.47 / 1.49 | 75 | 27.70 / 27.70 |
| import into a new store | bundles | 60.99 | 0.17 / 0.17 | 0.34 / 0.34 | 34 | 82.70 / 82.70 |

## volume: logical 4295.0 MB, closed store 72.3 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 10.92 | 3.45 / 3.83 | 12.42 / 14.10 | 116 | 72.78 / 72.78 |
| create | archive gzip | 17.90 | 0.29 / 0.30 | 0.97 / 0.97 | 49 | 72.78 / 72.78 |
| create | bundles | 23.68 | 0.40 / 0.39 | 1.31 / 1.32 | 29 | 84.39 / 84.39 |
| create | restic | 23.29 | 3.95 / 3.86 | 4.76 / 4.64 | 122 | 4353.45 / 4353.19 |
| create | tar.xz -9 | 5.18 | 27.75 | 28.13 | 675 | 496.48 |
| create | tar.zst -19 --long | 5.39 | 9.10 | 27.94 | 644 | 497.33 |
| verify | archive |  | 0.21 / 0.21 | 0.60 / 0.62 | 32 | 11.35 / 11.35 |
| verify | restic |  | 0.77 / 0.72 | 0.68 / 0.65 | 72 | 23.34 / 23.26 |
| inspect (bootstrap) | archive |  | 0.02 / 0.02 | 0.02 / 0.02 | 15 | 0.50 / 0.50 |
| restore all | archive |  | 1.37 / 1.44 | 1.36 / 1.41 | 54 | 33.57 / 33.57 |
| restore all | archive gzip |  | 0.88 / 0.91 | 0.87 / 0.90 | 57 | 46.36 / 46.36 |
| restore all | bundles |  | 0.49 / 0.46 | 0.51 / 0.48 | 50 | 147.64 / 147.64 |
| restore all | restic |  | 2.59 / 2.95 | 1.92 / 2.31 | 72 | 24.99 / 25.69 |
| restore all | tar.xz -9 |  | 0.66 | 0.88 | 66 | 253.45 |
| restore last | archive |  | 0.41 / 0.47 | 0.41 / 0.47 | 54 | 10.92 / 10.92 |
| restore last | archive gzip |  | 0.28 / 0.28 | 0.28 / 0.28 | 56 | 15.32 / 15.32 |
| restore last | bundles |  | 0.14 / 0.13 | 0.16 / 0.14 | 49 | 55.21 / 55.21 |
| restore last | python reader |  | 0.45 / 0.53 | 0.45 / 0.53 | 35 | 12.54 / 12.54 |
| restore last | restic |  | 0.61 / 0.64 | 0.47 / 0.49 | 73 | 6.75 / 7.56 |
| import into a new store | archive | 19.46 | 0.40 / 0.45 | 1.34 / 1.53 | 66 | 30.43 / 30.43 |
| import into a new store | bundles | 72.10 | 0.20 / 0.20 | 0.43 / 0.45 | 28 | 106.55 / 106.55 |

## text: logical 171.0 MB, closed store 90.6 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 14.44 | 4.85 / 5.17 | 16.55 / 17.71 | 122 | 104.31 / 104.31 |
| create | archive gzip | 21.24 | 0.48 / 0.50 | 1.28 / 1.32 | 71 | 104.31 / 104.31 |
| create | bundles | 28.65 | 0.66 / 0.70 | 1.63 / 1.63 | 43 | 155.76 / 155.76 |
| create | restic | 26.48 | 4.72 / 3.91 | 5.42 / 4.65 | 146 | 235.60 / 236.93 |
| create | tar.xz -9 | 12.03 | 102.09 | 102.64 | 675 | 349.88 |
| create | tar.zst -19 --long | 12.30 | 25.00 | 65.02 | 504 | 350.73 |
| create | git bundle | 14.63 | 11.72 | 24.14 | 90 | 232.19 |
| verify | archive |  | 0.39 / 0.43 | 0.93 / 0.97 | 53 | 15.47 / 15.47 |
| verify | restic |  | 1.07 / 0.72 | 1.07 / 0.73 | 77 | 28.49 / 28.51 |
| inspect (bootstrap) | archive |  | 0.01 / 0.01 | 0.01 / 0.01 | 15 | 0.56 / 0.56 |
| restore all | archive |  | 2.86 / 2.84 | 3.86 / 3.83 | 82 | 57.55 / 57.55 |
| restore all | archive gzip |  | 2.16 / 2.11 | 2.84 / 2.75 | 85 | 90.46 / 90.46 |
| restore all | bundles |  | 0.93 / 0.83 | 1.74 / 1.62 | 66 | 244.61 / 244.61 |
| restore all | restic |  | 5.04 / 3.99 | 4.40 / 3.36 | 76 | 84.53 / 86.33 |
| restore all | tar.xz -9 |  | 1.01 | 1.22 | 66 | 190.97 |
| restore last | archive |  | 0.57 / 0.54 | 0.72 / 0.68 | 78 | 9.61 / 9.61 |
| restore last | archive gzip |  | 0.43 / 0.40 | 0.55 / 0.51 | 79 | 16.04 / 16.04 |
| restore last | bundles |  | 0.20 / 0.20 | 0.36 / 0.36 | 61 | 61.48 / 61.48 |
| restore last | python reader |  | 0.58 / 0.58 | 0.58 / 0.58 | 42 | 11.33 / 11.33 |
| restore last | restic |  | 1.08 / 0.70 | 0.98 / 0.59 | 75 | 20.34 / 20.92 |
| one small file | archive |  | 0.06 / 0.06 | 0.06 / 0.06 | 26 | 1.22 / 1.22 |
| one small file | archive gzip |  | 0.06 / 0.04 | 0.05 / 0.05 | 26 | 1.43 / 1.43 |
| one small file | bundles |  | 0.08 / 0.08 | 0.10 / 0.09 | 33 | 24.44 / 24.44 |
| one small file | restic |  | 0.79 / 0.62 | 0.60 / 0.43 | 75 | 0.24 / 0.24 |
| import into a new store | archive | 27.79 | 0.89 / 0.86 | 2.27 / 2.24 | 92 | 38.76 / 38.76 |
| import into a new store | bundles | 27.87 | 0.43 / 0.42 | 0.85 / 0.83 | 39 | 85.93 / 85.93 |
