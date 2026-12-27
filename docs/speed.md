# Speed and memory

In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26, gofast v0.16.0), reading the text of the files of its second set took, with one worker and with 24: ODT 0.53 and 0.24 s (Kreuzberg 0.67 and 0.24 s, odfpy 25.93 and 14.86 s), ODS 1.32 and 0.73 s (calamine 2.18 and 1.28 s, Kreuzberg 5.28 and 2.56 s), ODP 0.24 and 0.04 s (odfpy 5.81 and 0.68 s). Go's garbage collector can be given more memory for less work with `GOGC` in the environment (or `debug.SetGCPercent` in a program); the library and its command keep Go's default, 100. The 1,200 files (600 of them ODT, 400 ODS, 200 ODP) of [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-25/REPORT.md) (351 MB), each read from disk and written as Markdown by one process (its wall time and peak memory, the median of 5 runs; measured with v0.16.0, in gofast v0.15.0, on 2026-12-25):

| `GOGC` | One worker | Peak | 24 workers | Peak |
|---|---|---|---|---|
| 100 (default) | 4.99 s | 336 MB | 1.33 s | 645 MB |
| 200 | 4.82 s | 453 MB | 1.26 s | 810 MB |
| 400 | 4.70 s | 531 MB | 1.24 s | 1,226 MB |
