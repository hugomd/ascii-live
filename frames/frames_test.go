package frames_test

import (
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hugomd/ascii-live/frames"
)

func TestRegisteredFrames(t *testing.T) {
	for name, source := range frames.FrameMap {
		t.Run(name, func(t *testing.T) {
			if source.GetSleep() <= 0 {
				t.Fatal("frame delay must be positive")
			}
			length := source.GetLength()
			if length < 0 {
				t.Fatal("frame length must not be negative")
			}
			if first := source.GetFrame(0); first == "" {
				t.Fatal("first frame must not be empty")
			} else if length > 0 && source.GetFrame(length) != first {
				t.Fatal("animation must wrap to its first frame")
			}
			for i := 0; i < length; i++ {
				if source.GetFrame(i) == "" {
					t.Fatalf("frame %d is empty", i)
				}
			}
		})
	}
}

func TestDune(t *testing.T) {
	source := frames.FrameMap["dune"]
	if source.GetLength() != 0 || source.GetSleep() != 80*time.Millisecond {
		t.Fatal("Dune must be continuous with an 80 ms frame delay")
	}

	// Concurrent reads must not advance the simulation once per viewer.
	start := time.Now()
	results := make(chan string, 512)
	var viewers sync.WaitGroup
	for n := 0; n < 8; n++ {
		viewers.Add(1)
		go func() {
			defer viewers.Done()
			for i := 0; i < 64; i++ {
				results <- source.GetFrame(0)
			}
		}()
	}
	viewers.Wait()
	close(results)
	maxFrames := 2 + int(time.Since(start)/source.GetSleep())
	seen := make(map[string]bool)
	for frame := range results {
		seen[frame] = true
	}
	if len(seen) > maxFrames {
		t.Fatalf("extra viewers accelerated Dune: got %d frames, want at most %d", len(seen), maxFrames)
	}

	time.Sleep(source.GetSleep())
	next := source.GetFrame(0)
	if seen[next] {
		t.Fatal("Dune must advance even when the server keeps requesting index zero")
	}
	if !strings.HasSuffix(next, "\x1b[0m") {
		t.Fatal("Dune must reset its ANSI colors")
	}
	plain := regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(next, "")
	if strings.ContainsRune(plain, '\x1b') {
		t.Fatal("Dune frames must leave screen and cursor control to the server")
	}
	rows := strings.Split(strings.TrimSuffix(plain, "\n"), "\n")
	if len(rows) != 34 {
		t.Fatalf("Dune has %d rows, want 32 scene rows and two footer rows", len(rows))
	}
	for y, row := range rows[:32] {
		if len(row) != 100 {
			t.Fatalf("Dune row %d has %d columns, want 100", y, len(row))
		}
	}
}
