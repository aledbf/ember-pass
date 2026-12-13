// jump: the game the time-travel video plays. One screen of a platformer with one life and no way
// to start again: a fall into the pit is a game over that stays, since the game is this process's
// memory and nothing is written to disk. The only way back to before the fall is to put the
// machine back. It advances by its own ticks, never by the clock.
//
//	jump -listen :8080
//
// GET / is the page, GET /state the game now, POST /input the keys held.
package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"
)

//go:embed page.html
var page []byte

// The level, in the page's pixels (240x135): ground with a pit in it, and a shrine gate past the pit.
const (
	ground   = 112.0 // the top of the ground
	pitFrom  = 142.0
	pitTo    = 172.0
	flagAt   = 222.0
	wide     = 12.0 // the player
	tall     = 14.0
	run      = 51.0 // pixels a second
	leap     = 157.5
	gravity  = 405.0
	dt       = 1.0 / 60
	lost     = 150.0 // below this, the fall is over
	screen   = 240.0
	coinSize = 6.0
)

type coin struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Taken bool    `json:"taken"`
}

type keys struct {
	Left  bool `json:"left"`
	Right bool `json:"right"`
	Jump  bool `json:"jump"`
}

type game struct {
	mu sync.Mutex

	PID    int     `json:"pid"`
	Port   int     `json:"port"`
	RunID  string  `json:"runID"`
	Tick   uint64  `json:"tick"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Moving bool    `json:"moving"`
	Faces  int     `json:"faces"`
	Coins  []coin  `json:"coins"`
	Score  int     `json:"score"`
	Lives  int     `json:"lives"`
	Status string  `json:"status"` // play, over or clear

	vy       float64
	standing bool
	held     keys
	jumped   bool // the jump key was down at the last tick: a jump is a press, not a hold
}

func start() *game {
	return &game{
		RunID: rand.Text()[:6],
		X:     10, Y: ground - tall, Faces: 1, Lives: 1, Status: "play", standing: true,
		Coins: []coin{{X: 32, Y: 103}, {X: 47, Y: 103}, {X: 62, Y: 103}, {X: 154, Y: 75}, {X: 196, Y: 103}},
	}
}

func overGround(x float64) bool {
	return x < pitFrom || x+wide > pitTo
}

func (g *game) tick() {
	g.Tick++
	if g.Status != "play" {
		return
	}
	vx := 0.0
	if g.held.Right {
		vx, g.Faces = run, 1
	}
	if g.held.Left {
		vx, g.Faces = -run, -1
	}
	g.Moving = vx != 0
	if g.held.Jump && !g.jumped && g.standing {
		g.vy, g.standing = -leap, false
	}
	g.jumped = g.held.Jump

	feet := g.Y + tall
	g.X = min(max(g.X+vx*dt, 0), screen-wide)
	// In the pit, its walls hold.
	if feet > ground+0.01 {
		g.X = min(max(g.X, pitFrom), pitTo-wide)
	}
	g.vy += gravity * dt
	g.Y += g.vy * dt
	g.standing = false
	if g.vy >= 0 && feet <= ground+0.01 && g.Y+tall >= ground && overGround(g.X) {
		g.Y, g.vy, g.standing = ground-tall, 0, true
	}
	for i := range g.Coins {
		c := &g.Coins[i]
		if !c.Taken && g.X < c.X+coinSize && g.X+wide > c.X && g.Y < c.Y+coinSize && g.Y+tall > c.Y {
			c.Taken = true
			g.Score++
		}
	}
	switch {
	case g.Y > lost:
		g.Status, g.Lives, g.Moving = "over", 0, false
	case g.standing && g.X+wide >= flagAt:
		g.Status, g.Moving = "clear", false
	}
}

func main() {
	listen := flag.String("listen", ":8080", "the address the page is served at")
	flag.Parse()

	listener, err := net.Listen("tcp", *listen)
	if err != nil {
		log.Fatal(err)
	}
	g := start()
	g.PID = os.Getpid()
	g.Port = listener.Addr().(*net.TCPAddr).Port
	fmt.Printf("PID %d   listening on :%d\n", g.PID, g.Port)
	go func() {
		for {
			g.mu.Lock()
			g.tick()
			g.mu.Unlock()
			time.Sleep(time.Second / 60)
		}
	}()

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(page)
	})
	http.HandleFunc("GET /state", func(w http.ResponseWriter, _ *http.Request) {
		g.mu.Lock()
		state, err := json.Marshal(g)
		g.mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(state)
	})
	http.HandleFunc("POST /input", func(w http.ResponseWriter, r *http.Request) {
		var held keys
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256)).Decode(&held); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		g.mu.Lock()
		g.held = held
		g.mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	})
	log.Fatal(http.Serve(listener, nil))
}
