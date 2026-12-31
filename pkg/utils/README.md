# utils

Вспомогательный пакет с инструментами.

## Benchmarks

```
goos: darwin
goarch: arm64
pkg: github.com/ParkhomenkoDV/Go/pkg/utils
cpu: Apple M4
BenchmarkAny_1elem_True-10              651370320                1.637 ns/op           0 B/op          0 allocs/op
BenchmarkAny_1elem_False-10             743855252                1.619 ns/op           0 B/op          0 allocs/op
BenchmarkAny_Empty-10                   745776457                1.602 ns/op           0 B/op          0 allocs/op
BenchmarkAny_3elem_TrueFirst-10         711171337                1.717 ns/op           0 B/op          0 allocs/op
BenchmarkAny_3elem_TrueLast-10          546982159                2.294 ns/op           0 B/op          0 allocs/op
BenchmarkAny_3elem_AllFalse-10          677157590                1.990 ns/op           0 B/op          0 allocs/op
BenchmarkAll_1elem_True-10              751328131                1.594 ns/op           0 B/op          0 allocs/op
BenchmarkAll_1elem_False-10             746027598                1.603 ns/op           0 B/op          0 allocs/op
BenchmarkAll_Empty-10                   745832659                1.601 ns/op           0 B/op          0 allocs/op
BenchmarkAll_3elem_AllTrue-10           684377793                2.139 ns/op           0 B/op          0 allocs/op
BenchmarkAll_3elem_FalseFirst-10        701275758                1.724 ns/op           0 B/op          0 allocs/op
BenchmarkAll_3elem_FalseLast-10         548005260                2.251 ns/op           0 B/op          0 allocs/op
```