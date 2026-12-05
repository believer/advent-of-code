# Advent of Code 2026

Go for main solutions again!

## Days

| Day                                                                                                                 | #1  | #1 Answer | #2  | #2 Answer |
| ------------------------------------------------------------------------------------------------------------------- | --- | --------: | --- | --------: |
| [Day 1: Dusty Shed](https://github.com/believer/advent-of-code/blob/master/go/2026/puzzles/day01/main.go)           | 🌟  | 236505828 | 🌟  | 275757876 |
| [Day 2: Fulminating Farmland](https://github.com/believer/advent-of-code/blob/master/go/2026/puzzles/day02/main.go) | 🌟  |      3895 | 🌟  |      6337 |
| [Day 3: Foggy Forest](https://github.com/believer/advent-of-code/blob/master/go/2026/puzzles/day03/main.go)         | 🌟  |       427 | 🌟  |      2675 |
| [Day 4: Perilous Pier](https://github.com/believer/advent-of-code/blob/master/go/2026/puzzles/day04/main.go)        | 🌟  |      8023 | 🌟  |      1524 |
| [Day 5: Rhythmic Factory](https://github.com/believer/advent-of-code/blob/master/go/2026/puzzles/day05/main.go)     | 🌟  |     17676 | 🌟  |  40180768 |

## Benchmarks

Using Go's built-in benchmarking with the [testing](https://pkg.go.dev/testing#hdr-Benchmarks) package. Computer is a 2021 MacBook Pro M1 Pro, 32 GB RAM.

| Day |     #1 | #1 Memory |      #2 | #2 Memory | Time improvement\*  | Memory improvement\* |
| --- | -----: | --------: | ------: | --------: | ------------------- | -------------------- |
| 1   |  80299 |   58.0 kB |   79573 |   58.0 kB | `68,77%` / `65,86%` | `52,76%` / `52,76%`  |
| 2   |  24622 |    3.0 kB |   16573 |    3.0 kB | `13,52%` / `79,39%` | `68,34%` / `80,65%`  |
| 3   |  64386 |  143.5 kB | 2164723 |  143.5 kB | `-7,22%` / `69,17%` | `0,00%` / `0,00%`    |
| 4   | 180250 |  115.4 kB |  177445 |  135.9 kB | `0,87%` / `85,57%`  | `0,00%` / `13,11%`   |
| 5   |  16347 |    4.6 kB |  467546 |  261.9 kB | `42,36%` / `90,79%` | `62,30%` / `88,29%`  |

Times are ns/op and memory is B/op allocated (from `-benchmem`). \* compared to first solution. A negative memory improvement means the current solution allocates more than the first one did.

### Previous solutions

| Day |     #1 | #1 Memory |      #2 | #2 Memory | Improvement | Link                                                                                                                           |
| --: | -----: | --------: | ------: | --------: | ----------: | ------------------------------------------------------------------------------------------------------------------------------ |
|   1 | 257121 |  122.8 kB |  233075 |  122.8 kB |    Baseline | [Link](https://github.com/believer/advent-of-code/blob/20c4dbdef85f1be869548dc99f52a21eb4adddc8/go/2026/puzzles/day01/main.go) |
|   2 |  28471 |    9.6 kB |   80426 |   15.6 kB |    Baseline | [Link](https://github.com/believer/advent-of-code/blob/0e34c5e96c031713441a436c6beb9598c2b8935a/go/2026/puzzles/day02/main.go) |
|   3 |  60048 |  143.5 kB | 7022463 |  143.5 kB |    Baseline | [Link](https://github.com/believer/advent-of-code/blob/5ab5d0f99da03d41d546d794f181d001a4bf42dc/go/2026/puzzles/day03/main.go) |
|   4 | 181825 |  115.4 kB | 1229674 |  156.4 kB |    Baseline | [Link](https://github.com/believer/advent-of-code/blob/f61ce54685d1152749f2a94f496edf781f223215/go/2026/puzzles/day04/main.go) |
|   5 |  28361 |   12.2 kB | 5074295 | 2236.8 kB |    Baseline | [Link](https://github.com/believer/advent-of-code/blob/0c5112622337ab67933883c0fb250a494b47d2ca/go/2026/puzzles/day05/main.go) |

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
