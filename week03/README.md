# Week 3: Concurrency

The program counts books after 2000 using a loop, channels and a mutex. All three ways give 325. The producer closes `jobs`, and the coordinator closes `results` after all workers finish. The mutex protects `total++`, and `ctx.Done()` tells workers to stop.

Run: `go run .` from the `week03` folder.

Results: all counts are `325`; the race demo shows `WARNING: DATA RACE`; the cancel demo shows `context canceled` and `all workers exited: true`.

B2 output: `10 20 0 false`.
