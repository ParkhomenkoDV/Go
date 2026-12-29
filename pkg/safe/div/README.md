# div

## Benchmarks 

```
goos: darwin
goarch: arm64
pkg: github.com/ParkhomenkoDV/Go/pkg/safe/div
cpu: Apple M4
BenchmarkDiv/native/int-10              1000000000               0.5252 ns/op          0 B/op          0 allocs/op
BenchmarkDiv/safe/int-10                1000000000               0.6419 ns/op          0 B/op          0 allocs/op
BenchmarkDiv/safe-with-zero-branch/int-10               1000000000               0.7626 ns/op          0 B/op          0 allocs/op
BenchmarkDiv/native/int64-10                            1000000000               0.5113 ns/op          0 B/op          0 allocs/op
BenchmarkDiv/safe/int64-10                              1000000000               0.6424 ns/op          0 B/op          0 allocs/op
BenchmarkDiv/native/float64-10                          1000000000               0.2494 ns/op          0 B/op          0 allocs/op
BenchmarkDiv/safe/float64-10                            1000000000               0.6345 ns/op          0 B/op          0 allocs/op
BenchmarkDivZero-10                                     688141623                1.746 ns/op           0 B/op          0 allocs/op
```