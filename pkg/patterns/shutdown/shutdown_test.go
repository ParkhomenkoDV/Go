package shutdown

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"
)

// --- helpers ---

// captureHandler — slog.Handler, складывающий записи в срез.
type captureHandler struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *captureHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h *captureHandler) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.records = append(h.records, r.Clone())
	return nil
}
func (h *captureHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *captureHandler) WithGroup(string) slog.Handler      { return h }

func (h *captureHandler) messages() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, len(h.records))
	for i, r := range h.records {
		out[i] = r.Message
	}
	return out
}

func cancelCtx() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// --- config / validation ---

func TestNew_Defaults(t *testing.T) {
	cfg, err := new()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.timeout != 10*time.Second {
		t.Errorf("timeout = %v, want 10s", cfg.timeout)
	}
	if cfg.workers != 1 {
		t.Errorf("workers = %d, want 1", cfg.workers)
	}
	if len(cfg.signals) != 2 {
		t.Errorf("signals = %v, want 2 defaults", cfg.signals)
	}
	if cfg.logger == nil {
		t.Error("logger = nil, want slog.Default()")
	}
}

func TestNew_NilStop(t *testing.T) {
	_, err := new(WithStops(nil))
	if err == nil {
		t.Fatal("expected error for nil stop")
	}
}

func TestNew_InvalidTimeout(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Nanosecond, -time.Second} {
		_, err := new(WithTimeout(d))
		if !errors.Is(err, ErrInvalidTimeout) {
			t.Errorf("WithTimeout(%v): got %v, want ErrInvalidTimeout", d, err)
		}
	}
}

func TestNew_InvalidWorkers(t *testing.T) {
	_, err := new(WithWorkers(0))
	if !errors.Is(err, ErrInvalidWorkers) {
		t.Errorf("got %v, want ErrInvalidWorkers", err)
	}
}

func TestSignalNames(t *testing.T) {
	cfg, err := new(WithSignals(syscall.SIGINT, syscall.SIGTERM))
	if err != nil {
		t.Fatal(err)
	}
	names := cfg.signalNames()
	if len(names) != 2 {
		t.Fatalf("got %v, want 2 names", names)
	}
	if names[0] != syscall.SIGINT.String() || names[1] != syscall.SIGTERM.String() {
		t.Errorf("got %v", names)
	}
}

func TestSignalNames_Empty(t *testing.T) {
	cfg, err := new(WithSignals())
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.signalNames()) != 0 {
		t.Errorf("expected empty names, got %v", cfg.signalNames())
	}
}

// --- Graceful: базовое поведение ---

func TestGraceful_ContextCancelledNoStops(t *testing.T) {
	if err := Graceful(cancelCtx(), WithLogger(nil)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGraceful_StopError(t *testing.T) {
	want := errors.New("boom")
	err := Graceful(cancelCtx(),
		WithLogger(nil),
		WithStops(func(context.Context) error { return want }),
	)
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func TestGraceful_MultipleErrorsJoined(t *testing.T) {
	e1 := errors.New("e1")
	e2 := errors.New("e2")
	err := Graceful(cancelCtx(),
		WithLogger(nil),
		WithStops(
			func(context.Context) error { return e1 },
			func(context.Context) error { return nil },
			func(context.Context) error { return e2 },
		),
	)
	if !errors.Is(err, e1) || !errors.Is(err, e2) {
		t.Fatalf("expected both errors, got %v", err)
	}
}

func TestGraceful_SequentialOrder(t *testing.T) {
	var (
		mu    sync.Mutex
		order []int
	)
	var stops []Stop
	for i := 0; i < 5; i++ {
		i := i
		stops = append(stops, func(context.Context) error {
			mu.Lock()
			order = append(order, i)
			mu.Unlock()
			return nil
		})
	}
	if err := Graceful(cancelCtx(), WithLogger(nil), WithStops(stops...)); err != nil {
		t.Fatal(err)
	}
	if len(order) != 5 {
		t.Fatalf("order = %v, want 5 elements", order)
	}
	for i, got := range order {
		if got != i {
			t.Fatalf("order[%d] = %d, want %d (order=%v)", i, got, i, order)
		}
	}
}

func TestGraceful_ParallelRespectsWorkers(t *testing.T) {
	var (
		mu      sync.Mutex
		current int
		maxConc int
		total   = 8
		workers = 4
		stops   = make([]Stop, total)
	)
	for i := 0; i < total; i++ {
		stops[i] = func(context.Context) error {
			mu.Lock()
			current++
			if current > maxConc {
				maxConc = current
			}
			mu.Unlock()

			time.Sleep(20 * time.Millisecond)

			mu.Lock()
			current--
			mu.Unlock()
			return nil
		}
	}
	if err := Graceful(cancelCtx(),
		WithLogger(nil),
		WithWorkers(uint(workers)),
		WithStops(stops...),
	); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if maxConc > workers {
		t.Fatalf("max concurrency %d exceeded workers=%d", maxConc, workers)
	}
	if maxConc < 2 {
		t.Fatalf("max concurrency %d: no parallelism observed", maxConc)
	}
}

func TestGraceful_ParallelAllRun(t *testing.T) {
	var count int32
	var mu sync.Mutex
	stops := make([]Stop, 6)
	for i := range stops {
		stops[i] = func(context.Context) error {
			mu.Lock()
			count++
			mu.Unlock()
			return nil
		}
	}
	if err := Graceful(cancelCtx(), WithLogger(nil), WithWorkers(3), WithStops(stops...)); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if count != 6 {
		t.Fatalf("count = %d, want 6", count)
	}
}

func TestGraceful_TimeoutSequential(t *testing.T) {
	err := Graceful(cancelCtx(),
		WithLogger(nil),
		WithTimeout(50*time.Millisecond),
		WithStops(func(c context.Context) error {
			<-c.Done()
			return c.Err()
		}),
	)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want DeadlineExceeded", err)
	}
}

func TestGraceful_TimeoutSequentialSkipsRemaining(t *testing.T) {
	var ran int32
	var mu sync.Mutex
	stops := []Stop{
		func(c context.Context) error {
			<-c.Done()
			mu.Lock()
			ran++
			mu.Unlock()
			return c.Err()
		},
		func(context.Context) error {
			mu.Lock()
			ran++
			mu.Unlock()
			return nil
		},
	}
	err := Graceful(cancelCtx(),
		WithLogger(nil),
		WithTimeout(30*time.Millisecond),
		WithStops(stops...),
	)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want DeadlineExceeded", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if ran != 1 {
		t.Fatalf("ran = %d, want 1 (second stop should be skipped)", ran)
	}
}

func TestGraceful_TimeoutParallel(t *testing.T) {
	err := Graceful(cancelCtx(),
		WithLogger(nil),
		WithTimeout(50*time.Millisecond),
		WithWorkers(2),
		WithStops(
			func(c context.Context) error { <-c.Done(); return c.Err() },
			func(c context.Context) error { <-c.Done(); return c.Err() },
		),
	)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want DeadlineExceeded", err)
	}
}

func TestGraceful_DetachedContextPreservesValues(t *testing.T) {
	type key struct{}
	parent := context.WithValue(context.Background(), key{}, "v")
	ctx, cancel := context.WithCancel(parent)
	cancel()

	var got any
	var hadNoErr bool
	err := Graceful(ctx,
		WithLogger(nil),
		WithStops(func(c context.Context) error {
			got = c.Value(key{})
			hadNoErr = c.Err() == nil
			return nil
		}),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got != "v" {
		t.Fatalf("value = %v, want 'v'", got)
	}
	if !hadNoErr {
		t.Fatal("hook context should not inherit parent cancellation")
	}
}

// --- Graceful: сигналы ---

func TestGraceful_Signal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signal handling test not supported on Windows")
	}

	// Защитный канал: даже если Graceful ещё не подписался, процесс не умрёт.
	protect := make(chan os.Signal, 1)
	signal.Notify(protect, syscall.SIGUSR1)
	defer signal.Stop(protect)

	done := make(chan error, 1)
	gotSig := make(chan os.Signal, 1)

	go func() {
		done <- Graceful(context.Background(),
			WithLogger(nil),
			WithSignals(syscall.SIGUSR1),
			WithOnSignal(func(s os.Signal) { gotSig <- s }),
			WithTimeout(time.Second),
		)
	}()

	// Дать Graceful зарегистрировать signal.Notify.
	time.Sleep(100 * time.Millisecond)

	if err := syscall.Kill(syscall.Getpid(), syscall.SIGUSR1); err != nil {
		t.Fatal(err)
	}

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for Graceful to return")
	}

	select {
	case s := <-gotSig:
		if s != syscall.SIGUSR1 {
			t.Fatalf("got signal %v, want SIGUSR1", s)
		}
	case <-time.After(time.Second):
		t.Fatal("onSignal was not called")
	}
}

func TestGraceful_EmptySignalsBlocksUntilCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() {
		done <- Graceful(ctx, WithLogger(nil), WithSignals())
	}()

	select {
	case <-done:
		t.Fatal("Graceful returned before context cancellation")
	case <-time.After(50 * time.Millisecond):
		// ok
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestGraceful_OnSignalNotCalledOnCancel(t *testing.T) {
	called := false
	err := Graceful(cancelCtx(),
		WithLogger(nil),
		WithOnSignal(func(os.Signal) { called = true }),
	)
	if err != nil {
		t.Fatal(err)
	}
	if called {
		t.Fatal("onSignal should not be called on context cancel")
	}
}

// --- Graceful: логирование ---

func TestGraceful_LogsLifecycle(t *testing.T) {
	h := &captureHandler{}
	logger := slog.New(h)

	err := Graceful(cancelCtx(),
		WithLogger(logger),
		WithStops(func(context.Context) error { return nil }),
	)
	if err != nil {
		t.Fatal(err)
	}

	msgs := h.messages()
	want := []string{
		"shutdown: waiting for signal or context cancellation",
		"shutdown: context cancelled",
		"shutdown: stop completed",
		"shutdown: finished successfully",
	}
	for _, w := range want {
		found := slices.Contains(msgs, w)
		if !found {
			t.Errorf("missing log message %q in %v", w, msgs)
		}
	}
}

func TestGraceful_LogsErrorOnStopFailure(t *testing.T) {
	h := &captureHandler{}
	logger := slog.New(h)

	_ = Graceful(cancelCtx(),
		WithLogger(logger),
		WithStops(func(context.Context) error { return errors.New("boom") }),
	)

	msgs := h.messages()
	foundFailed := false
	foundFinishedErr := false
	for _, m := range msgs {
		if m == "shutdown: stop failed" {
			foundFailed = true
		}
		if m == "shutdown: finished with error" {
			foundFinishedErr = true
		}
	}
	if !foundFailed {
		t.Errorf("missing 'shutdown: stop failed' in %v", msgs)
	}
	if !foundFinishedErr {
		t.Errorf("missing 'shutdown: finished with error' in %v", msgs)
	}
}

func TestGraceful_NilLoggerNoPanic(t *testing.T) {
	if err := Graceful(cancelCtx(),
		WithLogger(nil),
		WithStops(func(context.Context) error { return nil }),
	); err != nil {
		t.Fatal(err)
	}
}

// --- direct stop() tests (unit) ---

func TestStop_Empty(t *testing.T) {
	cfg := &config{workers: 1}
	if err := stop(context.Background(), cfg); err != nil {
		t.Fatalf("got %v, want nil", err)
	}
}

func TestStop_SequentialSkipsAfterTimeout(t *testing.T) {
	var ran int32
	stops := []Stop{
		func(c context.Context) error {
			<-c.Done()
			return c.Err()
		},
		func(context.Context) error {
			ran++
			return nil
		},
	}
	cfg := &config{workers: 1, stops: stops}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	err := stop(ctx, cfg)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want DeadlineExceeded", err)
	}
	if ran != 0 {
		t.Fatalf("ran = %d, want 0 (second stop must be skipped)", ran)
	}
}

func TestStop_WorkersCappedByLen(t *testing.T) {
	var (
		mu      sync.Mutex
		current int
		maxConc int
		workers = 100
		total   = 3
		stops   = make([]Stop, total)
	)
	for i := range total {
		stops[i] = func(context.Context) error {
			mu.Lock()
			current++
			if current > maxConc {
				maxConc = current
			}
			mu.Unlock()

			time.Sleep(10 * time.Millisecond)

			mu.Lock()
			current--
			mu.Unlock()
			return nil
		}
	}
	cfg := &config{workers: uint(workers), stops: stops}
	if err := stop(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if maxConc > total {
		t.Fatalf("maxConc = %d > total stops = %d", maxConc, total)
	}
}
