# Speed and memory

Messages are small, so the heap stays small and Go's garbage collector runs often. Memory can be traded for speed with `GOGC` in the environment (or `debug.SetGCPercent` in a program); the command and the library keep Go's default, 100. In [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-26/REPORT.md) (2026-12-26, gofast v0.16.0), reading the text of the messages of its second set took 0.23 s with one worker and 0.07 s with 24; Python's `email` took 0.30 and 0.07 s, mail-parser 0.29 and 0.08 s, Kreuzberg 0.70 and 0.24 s. The 600 messages of [the comparison of the series](https://github.com/go-fast-docs/go-fast/blob/main/bench/speed-2026-12-25/REPORT.md) (47 MB), each read from disk and written as Markdown by one process (its wall time and peak memory, the median of 5 runs; measured with v0.16.0, in gofast v0.15.0, on 2026-12-25):

| `GOGC` | One worker | Peak | 24 workers | Peak |
|---|---|---|---|---|
| 100 (default) | 0.49 s | 81 MB | 0.13 s | 253 MB |
| 200 | 0.45 s | 114 MB | 0.12 s | 364 MB |
| 400 | 0.43 s | 163 MB | 0.12 s | 362 MB |

**Large messages.** A message's bytes are let go as soon as nothing still to be read is in them, text that needs no cleaning is not copied to be cleaned, and the command writes the JSON as it goes, never whole. The command on one message of about 100 MiB, its peak heap (the heap's objects, in use or not yet collected, sampled every 0.1 ms) and the process's peak resident size, median of 5 runs (`GOMAXPROCS=2`, Go's default `GOGC`; v0.12.0, then this release; measured on 2026-12-10):

| Message | Text: heap | Resident | JSON: heap | Resident |
|---|---|---|---|---|
| Plain text body (English, ASCII) | 702.4 to 428.0 MiB | 719.1 to 556.3 MiB | 788.5 to 428.1 MiB | 921.6 to 556.3 MiB |
| Plain text body (French, UTF-8) | 598.7 to 544.5 MiB | 728.8 to 605.0 MiB | 878.4 to 544.5 MiB | 933.0 to 604.4 MiB |
| 75 MiB of text in a base64 attachment | 521.4 to 312.4 MiB | 586.4 to 391.5 MiB | 762.1 to 312.4 MiB | 823.2 to 349.2 MiB |
| Attached message with a plain text body | 702.4 to 428.0 MiB | 715.3 to 556.5 MiB | 788.5 to 428.1 MiB | 918.9 to 556.2 MiB |
| HTML body | 1,741.8 to 1,534.4 MiB | 1,936.3 to 1,797.4 MiB | 1,895.0 to 1,534.4 MiB | 2,182.6 to 1,797.8 MiB |

Markdown's figures are text's to within 3 MiB, but for two that vary from run to run: the base64 attachment's resident size with this release (347.8 MiB), and the HTML body's (heap 1,634.4 to 1,644.3 MiB, resident 1,893.7 to 1,838.8 MiB). The HTML body is read by go-fast-html, whose own memory is most of it. On the 7,551 messages above nothing changes: the median peak resident size of 10 runs is 22.0 MB with v0.12.0 and 22.4 MB with this release with one worker, 45.0 and 42.9 MB with 24.
