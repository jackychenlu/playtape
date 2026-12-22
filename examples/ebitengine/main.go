// Moth Patrol: click the moths before they reach the lamp. Drawn in code.
package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"os"
	"strconv"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const w, h = 640, 360

type moth struct {
	x, y, vx, vy, flap float64
	hit                int // ticks left of the hit effect; -1 while alive
}

type game struct {
	rng   *rand.Rand
	moths []moth
	tick  int
	score int
	shots [][3]float64 // x, y, age
}

func (g *game) spawn() moth {
	a := g.rng.Float64() * 2 * math.Pi
	m := moth{x: w/2 + math.Cos(a)*330, y: h/2 + math.Sin(a)*200, flap: g.rng.Float64() * 6, hit: -1}
	d := math.Hypot(w/2-m.x, h/2-m.y)
	m.vx, m.vy = (w/2-m.x)/d*0.8, (h/2-m.y)/d*0.8
	return m
}

func (g *game) Update() error {
	g.tick++
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		g.shots = append(g.shots, [3]float64{float64(x), float64(y), 0})
		for i := range g.moths {
			m := &g.moths[i]
			if m.hit < 0 && math.Hypot(m.x-float64(x), m.y-float64(y)) < 46 {
				m.hit, g.score = 24, g.score+1
			}
		}
	}
	for i := range g.moths {
		m := &g.moths[i]
		if m.hit > 0 {
			m.hit--
			continue
		}
		if m.hit == 0 || math.Hypot(m.x-w/2, m.y-h/2) < 26 {
			*m = g.spawn()
			continue
		}
		wob := math.Sin(float64(g.tick)/9+m.flap) * 0.7
		m.x, m.y = m.x+m.vx-m.vy*wob, m.y+m.vy+m.vx*wob
	}
	kept := g.shots[:0]
	for _, s := range g.shots {
		if s[2]++; s[2] < 16 {
			kept = append(kept, s)
		}
	}
	g.shots = kept
	return nil
}

func (g *game) Draw(dst *ebiten.Image) {
	dst.Fill(color.RGBA{24, 20, 38, 255})
	for i := 5; i > 0; i-- {
		r := float32(26*i) + float32(math.Sin(float64(g.tick)/20))*4
		vector.DrawFilledCircle(dst, w/2, h/2, r, color.RGBA{30, 24, 8, 30}, true)
	}
	vector.DrawFilledCircle(dst, w/2, h/2, 14, color.RGBA{255, 226, 140, 255}, true)
	for _, m := range g.moths {
		x, y := float32(m.x), float32(m.y)
		if m.hit >= 0 {
			vector.StrokeCircle(dst, x, y, float32(30-m.hit), 3, color.RGBA{255, 170, 90, 255}, true)
			continue
		}
		wing := float32(6 + 5*math.Abs(math.Sin(float64(g.tick)/3+m.flap)))
		c := color.RGBA{178, 164, 222, 255}
		vector.DrawFilledCircle(dst, x-wing, y, 7, c, true)
		vector.DrawFilledCircle(dst, x+wing, y, 7, c, true)
		vector.DrawFilledRect(dst, x-2, y-8, 4, 16, color.RGBA{92, 78, 130, 255}, true)
	}
	for _, s := range g.shots {
		vector.StrokeCircle(dst, float32(s[0]), float32(s[1]), float32(s[2])*3, 2, color.RGBA{255, 255, 255, 180}, true)
	}
	ebitenutil.DebugPrintAt(dst, fmt.Sprintf("MOTHS %d", g.score), 12, 10)
}

func (g *game) Layout(int, int) (int, int) { return w, h }

func main() {
	seed := time.Now().UnixNano()
	// playtape passes the tape's seed here, so every take has the same luck.
	if n, err := strconv.ParseInt(os.Getenv("PLAYTAPE_SEED"), 10, 64); err == nil {
		seed = n
	}
	g := &game{rng: rand.New(rand.NewSource(seed))}
	for range 7 {
		g.moths = append(g.moths, g.spawn())
	}
	ebiten.SetWindowSize(w, h)
	ebiten.SetWindowTitle("Moth Patrol")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
