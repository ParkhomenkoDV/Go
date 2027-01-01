# list

## Benchmarks

```
goos: darwin
goarch: arm64
pkg: github.com/ParkhomenkoDV/Go/pkg/safe/list
cpu: Apple M4
Benchmark_New-10                49264663                24.22 ns/op          112 B/op          2 allocs/op
Benchmark_List-10               729075345                1.632 ns/op           0 B/op          0 allocs/op
Benchmark_Map-10                10158112               117.3 ns/op           376 B/op          4 allocs/op
Benchmark_Set-10                10104589               118.7 ns/op           376 B/op          4 allocs/op
Benchmark_Len-10                747506169                1.600 ns/op           0 B/op          0 allocs/op
Benchmark_Cap-10                744995340                1.603 ns/op           0 B/op          0 allocs/op
Benchmark_Get-10                735794940                1.643 ns/op           0 B/op          0 allocs/op
Benchmark_GetOutOfRange-10      721676271                1.663 ns/op           0 B/op          0 allocs/op
Benchmark_Append/withCapacity-10                372532263                3.216 ns/op           0 B/op          0 allocs/op
Benchmark_Append/grow-10                        93965643                11.83 ns/op           80 B/op          1 allocs/op
Benchmark_Insert/head-10                        149551322                8.013 ns/op          16 B/op          0 allocs/op
Benchmark_Insert/middle-10                      144147217                8.323 ns/op           0 B/op          0 allocs/op
Benchmark_Insert/tail-10                        246171140                4.780 ns/op           0 B/op          0 allocs/op
Benchmark_Extend-10                             24491815                46.67 ns/op          320 B/op          3 allocs/op
Benchmark_Remove/head-10                        184975422                6.515 ns/op           0 B/op          0 allocs/op
Benchmark_Remove/middle-10                      145006416                8.245 ns/op           0 B/op          0 allocs/op
Benchmark_Remove/notFound-10                    310083027                3.893 ns/op           0 B/op          0 allocs/op
Benchmark_Pop-10                                735082420                1.650 ns/op           0 B/op          0 allocs/op
Benchmark_Index/first-10                        750269238                1.611 ns/op           0 B/op          0 allocs/op
Benchmark_Index/last-10                          5046472               239.2 ns/op             0 B/op          0 allocs/op
Benchmark_Index/notFound-10                      5020125               239.9 ns/op             0 B/op          0 allocs/op
Benchmark_Count-10                               5009164               242.6 ns/op             0 B/op          0 allocs/op
Benchmark_Contains-10                            9710508               125.5 ns/op             0 B/op          0 allocs/op
Benchmark_Intersect/oneList-10                    507625              2352 ns/op            4928 B/op         10 allocs/op
Benchmark_Intersect/twoLists-10                   394065              3025 ns/op            5800 B/op         15 allocs/op
Benchmark_IsValidIndex-10                       746872280                1.602 ns/op           0 B/op          0 allocs/op
```