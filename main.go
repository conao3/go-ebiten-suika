package main

import (
	"image/color"
	"log"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type Vector struct {
	x float32
	y float32
}

type StaticVector struct {
	p Vector // position
	v Vector // vector
}

type Ball struct {
	p Vector  // position
	v Vector  // velocity
	r float32 // radius
}

type Rect struct {
	p Vector  // position
	w float32 // width
	h float32 // height
}

type Game struct {
	ball            Ball
	fieldBalls      []Ball
	nextRadius      float32
	BallHorizontalV float32
}

const (
	width  float32 = 400.0
	height float32 = 300.0

	bin_w float32 = 150.0
	bin_h float32 = 200.0
)

var lstR = []float32{
	5.0, 10.0, 15.0, 20.0, 25.0, 30.0,
}

var gravity = Vector{
	x: 0,
	y: 0.4,
}

var binRect = Rect{
	p: Vector{
		x: (width / 2) - (bin_w / 2),
		y: 80,
	},
	w: bin_w,
	h: bin_h,
}

func (v *Vector) Minus() {
	v.x *= -1
	v.y *= -1
}

func (v *Vector) Length() float32 {
	return float32(math.Hypot(float64(v.x), float64(v.y)))
}

func (v *Vector) Angle() float32 {
	return float32(math.Atan2(float64(v.y), float64(v.x)))
}

func (v *Vector) Add(v2 Vector) {
	v.x += v2.x
	v.y += v2.y
}

func (v *Vector) Sub(v2 Vector) {
	v.Add(VectorMinus(v2))
}

func (v *Vector) Dot(v2 Vector) float32 {
	return v.x*v2.x + v.y*v2.y
}

func (v *Vector) Cross(v2 Vector) float32 {
	return v.x*v2.y - v.y*v2.x
}

func (v *Vector) AddScalar(v2 float32) {
	v.x += v2
	v.y += v2
}

func (v *Vector) SubScalar(v2 float32) {
	v.AddScalar(-v2)
}

func (v *Vector) MulScalar(v2 float32) {
	v.x *= v2
	v.y *= v2
}

func (v *Vector) DivScalar(v2 float32) {
	v.x /= v2
	v.y /= v2
}

func (v *Vector) Normalize() {
	length := math.Hypot(float64(v.x), float64(v.y))
	if length != 0 {
		v.x = float32(float64(v.x) / length)
		v.y = float32(float64(v.y) / length)
	}
}

func VectorMinus(v Vector) Vector {
	return Vector{
		x: -v.x,
		y: -v.y,
	}
}

func VectorLength(v Vector) float32 {
	return v.Length()
}

func VectorAngle(v Vector) float32 {
	return float32(math.Atan2(float64(v.y), float64(v.x)))
}

func VectorAdd(v1 Vector, v2 Vector) Vector {
	return Vector{
		x: v1.x + v2.x,
		y: v1.y + v2.y,
	}
}

func VectorSub(v1 Vector, v2 Vector) Vector {
	return VectorAdd(v1, VectorMinus(v2))
}

func VectorDot(v1 Vector, v2 Vector) float32 {
	return v1.x*v2.x + v1.y*v2.y
}

func VectorCross(v1 Vector, v2 Vector) float32 {
	return v1.x*v2.y - v1.y*v2.x
}

func VectorAddScalar(v Vector, v2 float32) Vector {
	return Vector{
		x: v.x + v2,
		y: v.y + v2,
	}
}

func VectorSubScalar(v Vector, v2 float32) Vector {
	return VectorAddScalar(v, -v2)
}

func VectorMulScalar(v Vector, v2 float32) Vector {
	return Vector{
		x: v.x * v2,
		y: v.y * v2,
	}
}

func VectorDivScalar(v Vector, v2 float32) Vector {
	v.DivScalar(v2)
	return v
}

func VectorNormalize(v Vector) Vector {
	v.Normalize()
	return v
}

func PickRandomRadius() float32 {
	inx := rand.Intn(len(lstR))
	return lstR[inx]
}

func NewBall() Ball {
	return newBall(PickRandomRadius())
}

func NewGame() *Game {
	g := &Game{}
	g.reset(PickRandomRadius)
	return g
}

func (g *Game) Update() error {
	g.tick(gameInput{
		left:    ebiten.IsKeyPressed(ebiten.KeyLeft),
		right:   ebiten.IsKeyPressed(ebiten.KeyRight),
		drop:    inpututil.IsKeyJustReleased(ebiten.KeySpace),
		restart: inpututil.IsKeyJustPressed(ebiten.KeyR),
	}, PickRandomRadius)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	ebitenutil.DebugPrintAt(screen, "Arrows: aim   Space: drop   R: restart", 8, 4)
	ebitenutil.DebugPrintAt(screen, "Next", 327, 14)

	binColor := color.RGBA{0, 255, 0, 255}
	left, top := binRect.p.x, binRect.p.y
	right, floor := left+binRect.w, top+binRect.h
	vector.StrokeLine(screen, left, top, left, floor, 1, binColor, false)
	vector.StrokeLine(screen, left, floor, right, floor, 1, binColor, false)
	vector.StrokeLine(screen, right, floor, right, top, 1, binColor, false)

	aimColor := color.RGBA{255, 90, 90, 255}
	vector.StrokeCircle(screen, g.ball.p.x, g.ball.p.y, g.ball.r, 1, aimColor, false)
	vector.StrokeCircle(screen, 338, 58, g.nextRadius, 1, aimColor, false)

	fieldColor := color.RGBA{80, 160, 255, 255}
	for _, ball := range g.fieldBalls {
		vector.StrokeCircle(screen, ball.p.x, ball.p.y, ball.r, 1, fieldColor, false)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return int(width), int(height)
}

func main() {
	ebiten.SetWindowSize(1000, 750)
	ebiten.SetWindowTitle("Suika Game")
	game := NewGame()
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
