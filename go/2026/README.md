# Advent of Code 2026

Go for main solutions again!

## Days

| Day                                                                                                       | #1  | #1 Answer | #2  | #2 Answer |
| --------------------------------------------------------------------------------------------------------- | --- | --------: | --- | --------: |
| [Day 1: Dusty Shed](https://github.com/believer/advent-of-code/blob/master/go/2026/puzzles/day01/main.go) | 🌟  | 236505828 | 🌟  | 275757876 |

## Benchmarks

Using Go's built-in benchmarking with the [testing](https://pkg.go.dev/testing#hdr-Benchmarks) package. Computer is a 2021 MacBook Pro M1 Pro, 32 GB RAM.

| Day |    #1 | #1 Memory |    #2 | #2 Memory | Time improvement\*  | Memory improvement\* |
| --- | ----: | --------: | ----: | --------: | ------------------- | -------------------- |
| 1   | 80299 |   58.0 kB | 79573 |   58.0 kB | `68,77%` / `65,86%` | `52,76%` / `52,76%`  |

Times are ns/op and memory is B/op allocated (from `-benchmem`). \* compared to first solution. A negative memory improvement means the current solution allocates more than the first one did.

### Previous solutions

| Day |     #1 | #1 Memory |     #2 | #2 Memory | Improvement | Link |
| --: | -----: | --------: | -----: | --------: | ----------: | ---- |
|   1 | 257121 |  122.8 kB | 233075 |  122.8 kB |    Baseline |      |

## Running

Run a day

```
make run DAY=<number>
```

Run test for a day

```
make test DAY=<number>
```

Create a new day (needs `cookie.txt` with the session cookie)

```
make create-day DAY=<number>
```
