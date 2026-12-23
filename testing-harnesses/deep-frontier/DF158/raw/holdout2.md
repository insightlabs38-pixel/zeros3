
## binary: logical 43.7 MB, closed store 38.7 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 9.25 | 7.57 / 7.12 | 25.38 / 23.31 | 199 | 40.07 / 40.07 |
| create | archive gzip | 15.93 | 0.27 / 0.25 | 0.80 / 0.77 | 76 | 40.07 / 40.07 |
| create | bundles | 16.41 | 0.25 / 0.24 | 0.81 / 0.79 | 33 | 42.35 / 42.35 |
| create | restic | 18.01 | 2.25 / 2.08 | 2.32 / 2.13 | 126 | 88.16 / 89.87 |
| create | first engine | 11.78 | 4.48 / 4.38 | 17.31 / 16.93 | 110 | 39.85 / 39.85 |
| create | tar.xz -9 | 6.56 | 20.64 | 20.70 | 445 | 87.90 |
| create | tar.zst -19 --long | 7.27 | 20.05 | 20.03 | 208 | 88.75 |
| create | git bundle | 12.80 | 5.01 | 4.76 | 91 | 47.02 |
| verify | archive |  | 0.21 / 0.21 | 0.59 / 0.64 | 58 | 9.34 / 9.34 |
| verify | restic |  | 0.64 / 0.61 | 0.50 / 0.50 | 73 | 18.13 / 18.19 |
| inspect (bootstrap) | archive |  | 0.01 / 0.01 | 0.01 / 0.01 | 15 | 0.06 / 0.06 |
| restore all | archive |  | 0.90 / 0.92 | 1.70 / 1.68 | 86 | 27.68 / 27.68 |
| restore all | archive gzip |  | 0.53 / 0.56 | 1.05 / 1.04 | 94 | 47.70 / 47.70 |
| restore all | bundles |  | 0.20 / 0.19 | 0.37 / 0.35 | 53 | 83.32 / 83.32 |
| restore all | first engine |  | 0.61 / 0.68 | 1.30 / 1.37 | 74 | 19.62 / 19.62 |
| restore all | restic |  | 2.01 / 1.72 | 1.49 / 1.19 | 73 | 32.21 / 34.57 |
| restore all | tar.xz -9 |  | 0.49 | 0.54 | 44 | 50.75 |
| restore last | archive |  | 0.29 / 0.31 | 0.59 / 0.53 | 81 | 9.23 / 9.23 |
| restore last | archive gzip |  | 0.19 / 0.16 | 0.32 / 0.33 | 86 | 15.90 / 15.90 |
| restore last | bundles |  | 0.06 / 0.06 | 0.11 / 0.11 | 48 | 33.85 / 33.85 |
| restore last | first engine |  | 0.21 / 0.17 | 0.39 / 0.34 | 60 | 5.94 / 5.94 |
| restore last | python reader |  | 0.46 / 0.41 | 0.45 / 0.41 | 64 | 10.91 / 10.91 |
| restore last | restic |  | 0.58 / 0.66 | 0.41 / 0.48 | 72 | 12.82 / 13.96 |
| import into a new store | archive | 16.39 | 0.44 / 0.41 | 1.34 / 1.31 | 86 | 25.43 / 25.43 |
| import into a new store | bundles | 16.39 | 0.13 / 0.11 | 0.27 / 0.25 | 34 | 34.88 / 34.88 |

## tree: logical 59.1 MB, closed store 32.6 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 3.81 | 2.58 / 2.79 | 8.13 / 8.32 | 187 | 37.17 / 37.17 |
| create | archive gzip | 7.15 | 0.29 / 0.30 | 0.63 / 0.67 | 77 | 37.17 / 37.17 |
| create | bundles | 8.52 | 0.21 / 0.20 | 0.68 / 0.63 | 28 | 36.87 / 36.87 |
| create | restic | 9.43 | 3.06 / 2.58 | 3.14 / 2.63 | 114 | 83.20 / 82.94 |
| create | first engine | 6.62 | 3.40 / 3.67 | 11.26 / 12.36 | 114 | 34.83 / 34.83 |
| create | tar.xz -9 | 2.77 | 35.88 | 36.06 | 614 | 122.91 |
| create | tar.zst -19 --long | 2.82 | 17.20 | 17.23 | 222 | 123.76 |
| create | git bundle | 4.11 | 4.36 | 8.93 | 46 | 89.81 |
| verify | archive |  | 0.20 / 0.19 | 0.40 / 0.37 | 66 | 4.31 / 4.31 |
| verify | restic |  | 0.62 / 0.77 | 0.53 / 0.69 | 75 | 10.55 / 10.55 |
| inspect (bootstrap) | archive |  | 0.03 / 0.03 | 0.03 / 0.03 | 18 | 0.52 / 0.52 |
| restore all | archive |  | 0.97 / 1.01 | 1.16 / 1.21 | 63 | 14.25 / 14.25 |
| restore all | archive gzip |  | 0.80 / 0.81 | 0.98 / 0.99 | 64 | 26.38 / 26.38 |
| restore all | bundles |  | 0.35 / 0.37 | 0.64 / 0.65 | 41 | 73.55 / 73.55 |
| restore all | first engine |  | 1.10 / 1.07 | 1.47 / 1.43 | 50 | 20.91 / 20.91 |
| restore all | restic |  | 2.76 / 2.81 | 2.16 / 2.20 | 75 | 27.48 / 27.50 |
| restore all | tar.xz -9 |  | 0.28 | 0.36 | 63 | 66.60 |
| restore last | archive |  | 0.24 / 0.27 | 0.28 / 0.32 | 63 | 3.56 / 3.56 |
| restore last | archive gzip |  | 0.21 / 0.24 | 0.25 / 0.29 | 64 | 6.60 / 6.60 |
| restore last | bundles |  | 0.09 / 0.09 | 0.17 / 0.18 | 27 | 24.07 / 24.07 |
| restore last | first engine |  | 0.35 / 0.32 | 0.51 / 0.47 | 51 | 6.94 / 6.94 |
| restore last | python reader |  | 0.23 / 0.27 | 0.22 / 0.27 | 60 | 5.06 / 5.06 |
| restore last | restic |  | 0.66 / 0.66 | 0.52 / 0.53 | 74 | 9.02 / 9.03 |
| one small file | archive |  | 0.03 / 0.04 | 0.03 / 0.04 | 19 | 0.52 / 0.52 |
| one small file | archive gzip |  | 0.03 / 0.03 | 0.03 / 0.03 | 20 | 0.88 / 0.88 |
| one small file | bundles |  | 0.02 / 0.02 | 0.02 / 0.02 | 23 | 11.51 / 11.51 |
| one small file | first engine |  | 0.04 / 0.04 | 0.04 / 0.04 | 19 | 0.52 / 0.52 |
| one small file | restic |  | 0.55 / 0.59 | 0.36 / 0.41 | 74 | 0.15 / 0.15 |
| import into a new store | archive | 8.57 | 0.34 / 0.34 | 0.84 / 0.86 | 80 | 12.57 / 12.57 |
| import into a new store | bundles | 32.49 | 0.13 / 0.12 | 0.24 / 0.22 | 32 | 41.37 / 41.37 |

## volume: logical 1073.7 MB, closed store 36.6 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 3.70 | 2.21 / 2.41 | 7.96 / 8.25 | 168 | 37.24 / 37.24 |
| create | archive gzip | 7.72 | 0.18 / 0.19 | 0.54 / 0.54 | 65 | 37.24 / 37.24 |
| create | bundles | 14.43 | 0.31 / 0.30 | 1.03 / 0.97 | 25 | 57.97 / 57.97 |
| create | restic | 14.90 | 3.51 / 3.12 | 3.70 / 3.26 | 111 | 1110.65 / 1111.18 |
| create | first engine | 6.82 | 3.05 / 2.87 | 11.21 / 10.83 | 110 | 36.97 / 36.97 |
| create | tar.xz -9 | 2.82 | 34.56 | 34.76 | 675 | 291.09 |
| create | tar.zst -19 --long | 2.89 | 10.84 | 21.95 | 461 | 291.93 |
| verify | archive |  | 0.10 / 0.11 | 0.28 / 0.29 | 52 | 3.98 / 3.98 |
| verify | restic |  | 0.74 / 0.71 | 0.64 / 0.62 | 73 | 14.94 / 14.94 |
| inspect (bootstrap) | archive |  | 0.01 / 0.01 | 0.01 / 0.01 | 15 | 0.29 / 0.29 |
| restore all | archive |  | 0.86 / 0.84 | 0.85 / 0.82 | 68 | 14.43 / 14.43 |
| restore all | archive gzip |  | 0.77 / 0.74 | 0.76 / 0.73 | 67 | 30.33 / 30.33 |
| restore all | bundles |  | 0.35 / 0.35 | 0.37 / 0.37 | 39 | 99.88 / 99.88 |
| restore all | first engine |  | 1.05 / 1.07 | 1.04 / 1.07 | 53 | 21.60 / 21.60 |
| restore all | restic |  | 2.98 / 2.51 | 2.27 / 1.81 | 73 | 15.29 / 15.21 |
| restore all | tar.xz -9 |  | 0.43 | 0.56 | 66 | 148.40 |
| restore last | archive |  | 0.19 / 0.20 | 0.19 / 0.20 | 67 | 3.61 / 3.61 |
| restore last | archive gzip |  | 0.20 / 0.21 | 0.20 / 0.21 | 67 | 7.58 / 7.58 |
| restore last | bundles |  | 0.10 / 0.08 | 0.12 / 0.10 | 46 | 36.16 / 36.16 |
| restore last | first engine |  | 0.34 / 0.37 | 0.34 / 0.37 | 53 | 7.10 / 7.10 |
| restore last | python reader |  | 0.24 / 0.25 | 0.24 / 0.24 | 63 | 5.65 / 5.65 |
| restore last | restic |  | 0.71 / 0.62 | 0.54 / 0.45 | 73 | 3.91 / 3.83 |
| import into a new store | archive | 9.20 | 0.21 / 0.26 | 0.67 / 0.79 | 79 | 12.93 / 12.93 |
| import into a new store | bundles | 36.49 | 0.13 / 0.14 | 0.28 / 0.31 | 28 | 71.44 / 71.44 |

## text: logical 244.6 MB, closed store 204.3 MB

| step | arm | MB | wall s | CPU s | RSS MB | read MB |
|---|---|---|---|---|---|---|
| create | archive | 9.16 | 5.82 / 4.87 | 21.24 / 17.96 | 251 | 212.11 / 212.11 |
| create | archive gzip | 29.19 | 0.67 / 0.71 | 2.18 / 2.31 | 92 | 212.11 / 212.11 |
| create | bundles | 35.48 | 0.68 / 0.68 | 2.15 / 2.10 | 34 | 227.20 / 227.20 |
| create | restic | 35.82 | 3.93 / 3.64 | 5.04 / 4.82 | 152 | 334.84 / 334.69 |
| create | first engine | 13.97 | 6.50 / 6.37 | 24.18 / 24.00 | 125 | 210.21 / 210.21 |
| create | tar.xz -9 | 5.69 | 103.41 | 103.93 | 675 | 493.32 |
| create | tar.zst -19 --long | 6.07 | 40.81 | 107.12 | 648 | 494.17 |
| create | git bundle | 10.12 | 19.44 | 42.18 | 266 | 272.44 |
| verify | archive |  | 0.35 / 0.36 | 0.89 / 0.93 | 60 | 9.87 / 9.87 |
| verify | restic |  | 0.93 / 0.92 | 0.96 / 0.98 | 76 | 36.86 / 36.81 |
| inspect (bootstrap) | archive |  | 0.01 / 0.01 | 0.01 / 0.01 | 15 | 0.35 / 0.35 |
| restore all | archive |  | 2.15 / 2.07 | 2.82 / 2.73 | 145 | 36.99 / 36.99 |
| restore all | archive gzip |  | 2.59 / 2.59 | 3.36 / 3.39 | 141 | 117.73 / 117.73 |
| restore all | bundles |  | 0.63 / 0.67 | 1.38 / 1.40 | 65 | 222.95 / 222.95 |
| restore all | first engine |  | 1.94 / 2.14 | 3.44 / 3.76 | 77 | 49.81 / 49.57 |
| restore all | restic |  | 3.71 / 4.05 | 3.15 / 3.50 | 75 | 68.04 / 63.94 |
| restore all | tar.xz -9 |  | 0.59 | 0.82 | 66 | 254.37 |
| restore last | archive |  | 0.56 / 0.50 | 0.73 / 0.66 | 138 | 9.25 / 9.25 |
| restore last | archive gzip |  | 0.68 / 0.71 | 0.88 / 0.91 | 141 | 29.43 / 29.43 |
| restore last | bundles |  | 0.18 / 0.17 | 0.38 / 0.38 | 61 | 78.05 / 78.05 |
| restore last | first engine |  | 0.48 / 0.50 | 0.85 / 0.88 | 74 | 12.50 / 12.55 |
| restore last | python reader |  | 0.54 / 0.53 | 0.54 / 0.53 | 77 | 10.72 / 10.72 |
| restore last | restic |  | 0.87 / 0.87 | 0.76 / 0.76 | 74 | 22.55 / 21.16 |
| one small file | archive |  | 0.05 / 0.06 | 0.05 / 0.06 | 30 | 1.02 / 1.02 |
| one small file | archive gzip |  | 0.04 / 0.04 | 0.04 / 0.04 | 26 | 1.47 / 1.47 |
| one small file | bundles |  | 0.05 / 0.05 | 0.06 / 0.05 | 27 | 31.66 / 31.66 |
| one small file | first engine |  | 0.04 / 0.04 | 0.04 / 0.04 | 23 | 0.87 / 0.87 |
| one small file | restic |  | 0.71 / 0.71 | 0.52 / 0.52 | 74 | 0.18 / 0.18 |
| import into a new store | archive | 35.13 | 0.84 / 0.85 | 2.56 / 2.71 | 130 | 42.60 / 42.60 |
| import into a new store | bundles | 35.13 | 0.32 / 0.29 | 0.82 / 0.75 | 42 | 81.11 / 81.11 |
