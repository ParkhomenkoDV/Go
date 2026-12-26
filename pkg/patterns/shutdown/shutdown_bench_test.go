package shutdown

import (
	"context"
	"errors"
	"testing"
)

func makeStops(n int, err error) []Stop {
	stops := make([]Stop, n)
	for i := range stops {
		e := err
		stops[i] = func(context.Context) error { return e }
	}
	return stops
}

// --- Graceful: полный жизненный цикл ---

func BenchmarkGraceful_10_Sequential(b *testing.B) {
	ctx := cancelCtx()
	stops := makeStops(10, nil)
	b.ReportAllocs()
	for b.Loop() {
		_ = Graceful(ctx, WithLogger(nil), WithStops(stops...))
	}
}

func BenchmarkGraceful_10_Parallel(b *testing.B) {
	ctx := cancelCtx()
	stops := makeStops(10, nil)
	b.ReportAllocs()
	for b.Loop() {
		_ = Graceful(ctx, WithLogger(nil), WithWorkers(4), WithStops(stops...))
	}
}

func BenchmarkGraceful_10_ParallelErrors(b *testing.B) {
	ctx := cancelCtx()
	stops := makeStops(10, errors.New("boom"))
	b.ReportAllocs()
	for b.Loop() {
		_ = Graceful(ctx, WithLogger(nil), WithWorkers(4), WithStops(stops...))
	}
}

func BenchmarkGraceful_NoStops(b *testing.B) {
	ctx := cancelCtx()
	b.ReportAllocs()
	for b.Loop() {
		_ = Graceful(ctx, WithLogger(nil))
	}
}

// --- stop(): только выполнение хуков ---

func BenchmarkStop_Sequential_1(b *testing.B) {
	cfg := &config{workers: 1, stops: makeStops(1, nil)}
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_ = stop(ctx, cfg)
	}
}

func BenchmarkStop_Sequential_10(b *testing.B) {
	cfg := &config{workers: 1, stops: makeStops(10, nil)}
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_ = stop(ctx, cfg)
	}
}

func BenchmarkStop_Sequential_10_Errors(b *testing.B) {
	cfg := &config{workers: 1, stops: makeStops(10, errors.New("boom"))}
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_ = stop(ctx, cfg)
	}
}

func BenchmarkStop_Parallel_10_W4(b *testing.B) {
	cfg := &config{workers: 4, stops: makeStops(10, nil)}
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_ = stop(ctx, cfg)
	}
}

func BenchmarkStop_Parallel_10_W10(b *testing.B) {
	cfg := &config{workers: 10, stops: makeStops(10, nil)}
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_ = stop(ctx, cfg)
	}
}

func BenchmarkStop_Parallel_10_W4_Errors(b *testing.B) {
	cfg := &config{workers: 4, stops: makeStops(10, errors.New("boom"))}
	ctx := context.Background()
	b.ReportAllocs()
	for b.Loop() {
		_ = stop(ctx, cfg)
	}
}

// --- new(): стоимость конфигурации ---

func BenchmarkNew_Defaults(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_, _ = new()
	}
}

func BenchmarkNew_WithOptions(b *testing.B) {
	stops := makeStops(10, nil)
	b.ReportAllocs()
	for b.Loop() {
		_, _ = new(
			WithLogger(nil),
			WithTimeout(5_000_000_000),
			WithWorkers(4),
			WithStops(stops...),
		)
	}
}
