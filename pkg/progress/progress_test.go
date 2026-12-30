package progress

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name         string
		interval     time.Duration
		desc         string
		length       uint8
		total        uint64
		showETA      bool
		wantInterval time.Duration
	}{
		{
			name:     "ok",
			interval: 500 * time.Millisecond,
			desc:     "test",
			length:   20,
			total:    100,
			showETA:  true,

			wantInterval: 500 * time.Millisecond,
		},
		{
			name:     "invalid interval",
			interval: -time.Second,
			desc:     "test",
			length:   20,
			total:    100,
			showETA:  true,

			wantInterval: minInterval,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			bar := New(test.interval, test.desc, test.length, test.total, test.showETA, true, false)

			if bar.interval != test.wantInterval {
				t.Errorf("interval = %v, want %v", bar.interval, test.wantInterval)
			}
			if bar.description != test.desc {
				t.Errorf("description = %q, want %q", bar.description, test.desc)
			}
			if bar.length != test.length {
				t.Errorf("length = %d, want %d", bar.length, test.length)
			}
			if bar.total != test.total {
				t.Errorf("total = %d, want %d", bar.total, test.total)
			}
			if bar.done.Load() != 0 {
				t.Errorf("done = %d, want 0", bar.done.Load())
			}
			if bar.errs.Load() != 0 {
				t.Errorf("errs = %d, want 0", bar.errs.Load())
			}
			if !bar.showETA || !bar.showSpeed || bar.leave {
				t.Errorf("ShowETA=%v, ShowSpeed=%v, Leave=%v, want true, true, false", bar.showETA, bar.showSpeed, bar.leave)
			}
		})
	}

}

func TestAddAndAddError(t *testing.T) {
	bar := New(time.Second, "", 0, 0, false, false, false)
	bar.Add(5)
	if bar.done.Load() != 5 {
		t.Errorf("done = %d, want 5", bar.done.Load())
	}
	bar.AddError(3)
	if bar.errs.Load() != 3 {
		t.Errorf("errs = %d, want 3", bar.errs.Load())
	}
}

func TestGetLoad(t *testing.T) {
	tests := []struct {
		want string
		done uint64
	}{
		{"|          |", 0},
		{"|-----     |", 50},
		{"|----------|", 100},
		{"|---       |", 33},
	}
	for _, tt := range tests {
		bar := &Bar{length: 10, total: 100}
		got := bar.getLoad(tt.done)
		if got != tt.want {
			t.Errorf("getLoad(%v) = %q, want %q", tt.done, got, tt.want)
		}
	}

	t.Run("шкала отключена", func(t *testing.T) {
		bar := &Bar{total: 100}
		if s := bar.getLoad(50); s != "" {
			t.Errorf("getLoad with Length=0 = %q, want empty", s)
		}
	})

	t.Run("план неизвестен", func(t *testing.T) {
		bar := Bar{length: 10}
		if s := bar.getLoad(50); s != "" {
			t.Errorf("getLoad with Total=0 = %q, want empty", s)
		}
	})
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name string
		want string
		dur  time.Duration
	}{
		{"нулевая", "0h0m0s", 0},
		{"только секунды", "0h0m5s", 5 * time.Second},
		{"только минуты", "0h2m0s", 2 * time.Minute},
		{"только часы", "3h0m0s", 3 * time.Hour},
		{"часы+минуты", "2h30m0s", 2*time.Hour + 30*time.Minute},
		{"часы+минуты+секунды", "1h20m15s", 1*time.Hour + 20*time.Minute + 15*time.Second},
		{"округление вверх", "1h20m16s", 1*time.Hour + 20*time.Minute + 15*time.Second + 500*time.Millisecond},
		{"округление вниз", "1h20m15s", 1*time.Hour + 20*time.Minute + 15*time.Second + 200*time.Millisecond},
		{"большая длительность", "100h0m0s", 100 * time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatDuration(tt.dur)
			if got != tt.want {
				t.Errorf("formatDuration(%v) = %q, want %q", tt.dur, got, tt.want)
			}
		})
	}
}

var err = errors.New("test error")

func work(i int) error {
	time.Sleep(100 * time.Millisecond)
	if i%2 == 0 {
		return nil
	}
	return err
}

func TestStart(t *testing.T) {
	t.Parallel()

	t.Run("sync", func(t *testing.T) {
		bar := New(500*time.Millisecond, "TestLoading", 50, 100, true, true, true)
		defer bar.Start(context.Background())()

		// Симуляция работы
		for i := range 5 {
			bar.Add(1)
			if err := work(i); err != nil {
				bar.AddError(1)
			}
		}
	})

	t.Run("parallel", func(t *testing.T) {
		var (
			wgBar             sync.WaitGroup // ждун
			bar               = New(500*time.Millisecond, "TestLoading", 50, 100, true, true, true)
			ctxBar, cancelBar = context.WithCancel(context.Background())
		)
		wgBar.Go(func() {
			bar.Show(ctxBar)
		})

		for i := range 5 {
			bar.Add(1)
			if err := work(i); err != nil {
				bar.AddError(1)
			}
		}

		cancelBar()
		wgBar.Wait()
	})
}
