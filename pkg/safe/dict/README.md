# dict

## Benchmarks

```
goos: darwin
goarch: arm64
pkg: github.com/ParkhomenkoDV/Go/pkg/safe/dict
cpu: Apple M4
Benchmark_Map-10                632544549                1.790 ns/op           0 B/op          0 allocs/op
Benchmark_Keys-10               16237747                72.79 ns/op           80 B/op          1 allocs/op
Benchmark_Values-10             12317440                94.66 ns/op          160 B/op          1 allocs/op
Benchmark_Len-10                671122014                1.789 ns/op           0 B/op          0 allocs/op
Benchmark_Get-10                317962110                3.769 ns/op           0 B/op          0 allocs/op
Benchmark_Set-10                181618825                6.602 ns/op           0 B/op          0 allocs/op
Benchmark_Intersect-10            670755              1671 ns/op            3584 B/op          6 allocs/op
```