package frames

import (
	"math"
	"math/rand"
	"strings"
	"sync"
	"time"
)

const (
	duneWidth  = 100
	duneHeight = 32
	duneDelay  = 80 * time.Millisecond
)

// Dune is a continuous simulation shared by viewers, like the clock sources.
var Dune = FrameType{
	GetFrame:  newDuneFrameSource(),
	GetLength: func() int { return 0 },
	GetSleep:  func() time.Duration { return duneDelay },
}

type duneParticle struct {
	x, y  float64
	speed float64
}

func newDuneFrameSource() func(int) string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	sand := make([]duneParticle, 180)

	for i := range sand {
		sand[i] = duneParticle{
			x:     rng.Float64() * duneWidth,
			y:     rng.Float64() * duneHeight,
			speed: 0.2 + rng.Float64()*1.2,
		}
	}

	var mu sync.Mutex
	var last time.Time
	var cached string
	frame := 0
	return func(_ int) string {
		mu.Lock()
		defer mu.Unlock()
		// Extra viewers reuse the current frame rather than accelerating the scene.
		// Idle periods pause the simulation; no background loop or catch-up is needed.
		if cached != "" && time.Since(last) < duneDelay {
			return cached
		}
		cached = drawDune(frame, sand, rng)
		last = time.Now()

		for i := range sand {
			sand[i].x += sand[i].speed
			sand[i].y += math.Sin(float64(frame+i)*0.09) * 0.08
			if sand[i].x >= duneWidth {
				sand[i].x = 0
				sand[i].y = rng.Float64() * duneHeight
			}
		}
		frame++
		return cached
	}
}

func drawDune(frame int, sand []duneParticle, rng *rand.Rand) string {
	screen := make([][]rune, duneHeight)
	for y := range screen {
		screen[y] = make([]rune, duneWidth)
		for x := range screen[y] {
			screen[y][x] = ' '
		}
	}

	// Stars fade as the sun sinks.
	night := (math.Sin(float64(frame)*0.003) + 1) / 2
	for i := 0; i < 55; i++ {
		x := rng.Intn(duneWidth)
		y := rng.Intn(12)
		if rng.Float64() < night {
			screen[y][x] = '.'
		}
	}

	// Sun and atmospheric glow.
	sunX := duneWidth - 20
	sunY := 5 + int(2*math.Sin(float64(frame)*0.01))
	for y := sunY - 2; y <= sunY+2; y++ {
		for x := sunX - 4; x <= sunX+4; x++ {
			if x >= 0 && x < duneWidth && y >= 0 && y < duneHeight {
				if (x-sunX)*(x-sunX)+(y-sunY)*(y-sunY) <= 16 {
					screen[y][x] = 'O'
				}
			}
		}
	}

	// Distant ridges and foreground dunes.
	for x := 0; x < duneWidth; x++ {
		back := 13 + int(2*math.Sin(float64(x)*0.08+float64(frame)*0.006))
		mid := 18 + int(3*math.Sin(float64(x)*0.055+1.8))
		front := 24 + int(4*math.Sin(float64(x)*0.035+3.1+float64(frame)*0.004))

		if back >= 0 && back < duneHeight {
			screen[back][x] = '_'
		}
		if mid >= 0 && mid < duneHeight {
			screen[mid][x] = '_'
		}
		if front >= 0 && front < duneHeight {
			screen[front][x] = '_'
		}

		for y := back + 1; y < duneHeight; y++ {
			if y < mid {
				screen[y][x] = '.'
			} else if y < front {
				screen[y][x] = ':'
			} else {
				screen[y][x] = ' '
			}
		}
		for y := mid + 1; y < duneHeight; y++ {
			if y < front {
				screen[y][x] = ':'
			}
		}
		for y := front + 1; y < duneHeight; y++ {
			screen[y][x] = ' '
		}
	}

	// Windblown grains cross the scene.
	for _, p := range sand {
		x, y := int(p.x), int(p.y)
		if x >= 0 && x < duneWidth && y >= 0 && y < duneHeight && screen[y][x] == ' ' {
			screen[y][x] = '.'
		}
	}

	// A segmented worm silhouette travels beneath the sand.
	wormX := (frame/2)%(duneWidth+30) - 30
	wormY := 21 + int(2*math.Sin(float64(frame)*0.035))
	worm := "~~~~~====~~~~~"
	for i, ch := range worm {
		x := wormX + i
		y := wormY + int(2*math.Sin(float64(i)*0.45))
		if x >= 0 && x < duneWidth && y >= 0 && y < duneHeight {
			screen[y][x] = ch
		}
	}

	// Render with ANSI colors.
	var output strings.Builder
	for y, row := range screen {
		for _, ch := range row {
			switch {
			case ch == 'O':
				output.WriteString("\033[38;5;221m")
			case ch == '~' || ch == '=':
				output.WriteString("\033[38;5;250m")
			case y < 12:
				output.WriteString("\033[38;5;245m")
			case ch == '_':
				output.WriteString("\033[38;5;230m")
			case ch == ':':
				output.WriteString("\033[38;5;179m")
			default:
				output.WriteString("\033[38;5;136m")
			}
			output.WriteRune(ch)
		}
		output.WriteString("\033[0m\n")
	}

	output.WriteString("\033[38;5;214m")
	output.WriteString("  ARRAKIS  |  Wind-carved dunes, drifting sand, and a distant worm\n")
	output.WriteString("  Ctrl+C to exit\n")
	output.WriteString("\033[0m")
	return output.String()
}
