// Recovered from Go type descriptors in the binary (exact field names, order, tags).
// Which file each type was originally declared in is unknown; they are collected here.
package main

import (
	"sync"
	"sync/atomic"
)

type sect map[string]string // methods: num, numOr, axis, is(string) bool

type sceFile struct {
	head sect
	by   map[string]map[string]sect
}

type vec [3]float64 // methods: add, sub, mul, dot, cross (all inlined)

type ij [2]int

type span struct {
	lo int
	hi int
}

type plane struct {
	n vec
	d float64
}

type block struct {
	planes []plane
	min    vec
	max    vec
}

type spawnPoint struct {
	pos      vec
	a        bool
	b        bool
	profiles []string
}

type level struct { // methods: solid, ray
	blocks []block
	spawns []spawnPoint
	partly bool
}

type room struct { // methods: heights, ahead
	Dist  float64
	Yaw   float64
	X1    float64
	X2    float64
	W1    float64
	W2    float64
	In    float64
	Out   float64
	Floor float64
	Ceil  float64
	Start float64
	Drop  float64
	Low   []float64
	High  []float64
	Me    [5]float64
	Turn  [2]float64
	Plain bool
	Push  []float64 `json:",omitempty"`
	Left  int       `json:",omitempty"`
	V     int
}

type pat struct {
	weight float64
	LrMin  float64
	LrMax  float64
	Left   float64
	PMin   float64
	PMax   float64
	Stop   float64
	Side   float64
	Dmin   float64
	Dmax   float64
	Fb     float64
	FbMin  float64
	FbMax  float64
	React  float64
	ChMin  float64
	ChMax  float64
	Jf     float64
	JMin   float64
	JMax   float64
	UdMin  float64
	UdMax  float64
	UpMin  float64
	UpMax  float64
}

type move struct {
	Kind   float64
	Speed  float64
	Dur    float64
	End    float64
	Max    float64
	Start  float64
	Regen  float64
	Gap    float64
	Dmin   float64
	Dmax   float64
	HP     float64
	Ground float64
	Air    float64
}

type row struct {
	Rad    float64
	Tall   float64
	Spawn  float64
	Vmax   float64
	Acc    float64
	AccAir float64
	Vert   float64
	Ylo    float64
	Yhi    float64
	Vup    float64
	Aup    float64
	Vdn    float64
	Adn    float64
	Grav   float64
	Jv     float64
	JetV   float64
	JetA   float64
	Life   float64
	Need   float64
	Wait   float64
	WaitX  float64
	Block  float64
	Ys     float64
	Bmin   float64
	Bmax   float64
	pats   []pat
	moves  []move
	Amin   float64
	Amax   float64
	Ach    float64
}

type scenario struct { // methods: walls, box, space, me, push, length() string, match() int
	Name  string
	Desc  string
	Down  float64
	Far   float64
	Push  []float64
	Hero  int
	Mix   bool
	Time  float64
	Kills int
	Clock bool
	Rows  []row
	Room  *room
	Walk  float64
	Eye   float64
	Notes []string
	rough bool
	Why   string
}

type settings struct { // methods: valid, apply(string) string
	Time      int     `json:"time"`
	Size      int     `json:"size"`
	Speed     int     `json:"speed"`
	Sound     bool    `json:"sound"`
	Bot       int     `json:"bot"`
	Air       int     `json:"air"`
	Outline   bool    `json:"outline"`
	Move      bool    `json:"move"`
	Quick     bool    `json:"quick"`
	Roof      bool    `json:"roof"`
	TextScale float64 `json:"textScale"`
	Debug     bool    `json:"debug"`
}

type item struct {
	Name  string `json:"name"`
	File  string `json:"file"`
	Text  string `json:"text,omitempty"`
	Match int    `json:"match"`
	Hero  bool   `json:"hero"`
	Info  string `json:"info"`
	Room  *room  `json:"room,omitempty"`
	Off   bool   `json:"off,omitempty"`
}

type saved struct {
	Version int      `json:"version"`
	Game    string   `json:"game"`
	BaseOff [8]bool  `json:"defaultsOff"`
	Items   []item   `json:"items"`
	Folders []string `json:"folders"`
	Set     settings `json:"settings"`
}

type found struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Folder string `json:"folder"`
	Match  int    `json:"match"`
	Hero   bool   `json:"hero"`
	Kind   string `json:"kind"`
	Info   string `json:"info"`
	sum    string
}

type req struct {
	ID     string
	Name   string
	Text   string
	Folder string
	Index  int
	To     int
	On     bool
	Base   bool
	Set    *settings
}

type app struct { // methods: load, upgrade, save, scan, refresh, add, tooBig, problem, make, state, serve, file() string
	sync.Mutex
	saved
	found   []found
	scanned bool
	stale   bool
	dir     string
	guess   string
	picking atomic.Bool
	live    atomic.Int32
	lastOff atomic.Int64
}
