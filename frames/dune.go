package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"os/signal"
	"time"
)

const (
	width  = 100
	height = 32
)

type particle struct {
	x, y  float64
	speed float64
}

func main() {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	sand := make([]particle, 180)

	for i := range sand {
		sand[i] = particle{
			x:     rng.Float64() * width,
			y:     rng.Float64() * height,
			speed: 0.2 + rng.Float64()*1.2,
		}
	}

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)
	go func() {
		<-interrupt
		fmt.Print("\033[?25h\033[0m\n")
		os.Exit(0)
	}()

	fmt.Print("\033[?25l")
	defer fmt.Print("\033[?25h\033[0m\n")

	for frame := 0; ; frame++ {
		draw(frame, sand, rng)
		time.Sleep(80 * time.Millisecond)

		for i := range sand {
			sand[i].x += sand[i].speed
			sand[i].y += math.Sin(float64(frame+i)*0.09) * 0.08
			if sand[i].x >= width {
				sand[i].x = 0
				sand[i].y = rng.Float64() * height
			}
		}
	}
}

func draw(frame int, sand []particle, rng *rand.Rand) {
	screen := make([][]rune, height)
	for y := range screen {
		screen[y] = make([]rune, width)
		for x := range screen[y] {
			screen[y][x] = ' '
		}
	}

	// Stars fade as the sun sinks.
	night := (math.Sin(float64(frame)*0.003) + 1) / 2
	for i := 0; i < 55; i++ {
		x := rng.Intn(width)
		y := rng.Intn(12)
		if rng.Float64() < night {
			screen[y][x] = '.'
		}
	}

	// Sun and atmospheric glow.
	sunX := width - 20
	sunY := 5 + int(2*math.Sin(float64(frame)*0.01))
	for y := sunY - 2; y <= sunY+2; y++ {
		for x := sunX - 4; x <= sunX+4; x++ {
			if x >= 0 && x < width && y >= 0 && y < height {
				if (x-sunX)*(x-sunX)+(y-sunY)*(y-sunY) <= 16 {
					screen[y][x] = 'O'
				}
			}
		}
	}

	// Distant ridges and foreground dunes.
	for x := 0; x < width; x++ {
		back := 13 + int(2*math.Sin(float64(x)*0.08+float64(frame)*0.006))
		mid := 18 + int(3*math.Sin(float64(x)*0.055+1.8))
		front := 24 + int(4*math.Sin(float64(x)*0.035+3.1+float64(frame)*0.004))

		if back >= 0 && back < height {
			screen[back][x] = '_'
		}
		if mid >= 0 && mid < height {
			screen[mid][x] = '_'
		}
		if front >= 0 && front < height {
			screen[front][x] = '_'
		}

		for y := back + 1; y < height; y++ {
			if y < mid {
				screen[y][x] = '.'
			} else if y < front {
				screen[y][x] = ':'
			} else {
				screen[y][x] = ' '
			}
		}
		for y := mid + 1; y < height; y++ {
			if y < front {
				screen[y][x] = ':'
			}
		}
		for y := front + 1; y < height; y++ {
			screen[y][x] = ' '
		}
	}

	// Windblown grains cross the scene.
	for _, p := range sand {
		x, y := int(p.x), int(p.y)
		if x >= 0 && x < width && y >= 0 && y < height && screen[y][x] == ' ' {
			screen[y][x] = '.'
		}
	}

	// A segmented worm silhouette travels beneath the sand.
	wormX := (frame/2)%(width+30) - 30
	wormY := 21 + int(2*math.Sin(float64(frame)*0.035))
	worm := "~~~~~====~~~~~"
	for i, ch := range worm {
		x := wormX + i
		y := wormY + int(2*math.Sin(float64(i)*0.45))
		if x >= 0 && x < width && y >= 0 && y < height {
			screen[y][x] = ch
		}
	}

	// Render with ANSI colors.
	fmt.Print("\033[H\033[2J")
	for y, row := range screen {
		for _, ch := range row {
			switch {
			case ch == 'O':
				fmt.Print("\033[38;5;221m")
			case ch == '~' || ch == '=':
				fmt.Print("\033[38;5;250m")
			case y < 12:
				fmt.Print("\033[38;5;245m")
			case ch == '_':
				fmt.Print("\033[38;5;230m")
			case ch == ':':
				fmt.Print("\033[38;5;179m")
			default:
				fmt.Print("\033[38;5;136m")
			}
			fmt.Printf("%c", ch)
		}
		fmt.Print("\033[0m\n")
	}

	fmt.Print("\033[38;5;214m")
	fmt.Println("  ARRAKIS  |  Wind-carved dunes, drifting sand, and a distant worm")
	fmt.Println("  Ctrl+C to exit")
	fmt.Print("\033[0m")
}
