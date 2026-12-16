package main

const (
	aimAcceleration = 0.3
	physicsSubsteps = 4
	physicsStep     = 1.0 / physicsSubsteps
	ballRestitution = 0.4
	wallRestitution = 0.4
	restSpeed       = 0.35
)

type gameInput struct {
	left, right, drop, restart bool
}

func newBall(radius float32) Ball {
	return Ball{p: Vector{x: width / 2, y: 50}, r: radius}
}

func (g *Game) reset(pickRadius func() float32) {
	*g = Game{ball: newBall(pickRadius()), nextRadius: pickRadius()}
}

func (g *Game) tick(input gameInput, pickRadius func() float32) {
	if input.restart {
		g.reset(pickRadius)
		return
	}

	// Game also supports initialization from its zero value.
	if g.ball.r == 0 {
		g.ball = newBall(pickRadius())
	}
	if g.nextRadius == 0 {
		g.nextRadius = pickRadius()
	}

	// Drop at the last displayed position before moving the next ball.
	if input.drop {
		g.dropBall(pickRadius)
	}
	switch {
	case input.left:
		g.BallHorizontalV = min(g.BallHorizontalV, 0) - aimAcceleration
	case input.right:
		g.BallHorizontalV = max(g.BallHorizontalV, 0) + aimAcceleration
	default:
		g.BallHorizontalV = 0
	}
	g.ball.p.x += g.BallHorizontalV
	if clamped := clampAim(g.ball.p.x, g.ball.r); clamped != g.ball.p.x {
		g.ball.p.x = clamped
		g.BallHorizontalV = 0
	}

	g.stepPhysics()
}

func clampAim(x, radius float32) float32 {
	return min(max(x, binRect.p.x+radius), binRect.p.x+binRect.w-radius)
}

func (g *Game) dropBall(pickRadius func() float32) {
	g.ball.p.x = clampAim(g.ball.p.x, g.ball.r)
	g.fieldBalls = append(g.fieldBalls, g.ball)
	x := g.ball.p.x
	g.ball = newBall(g.nextRadius)
	g.ball.p.x = clampAim(x, g.ball.r)
	g.nextRadius = pickRadius()
}

func (g *Game) stepPhysics() {
	// Smaller steps reduce the risk of falling balls passing through smaller balls.
	for range physicsSubsteps {
		for i := range g.fieldBalls {
			ball := &g.fieldBalls[i]
			ball.v.Add(VectorMulScalar(gravity, physicsStep))
			ball.p.Add(VectorMulScalar(ball.v, physicsStep))
		}

		for i := range g.fieldBalls {
			for j := i + 1; j < len(g.fieldBalls); j++ {
				resolveBallCollision(&g.fieldBalls[i], &g.fieldBalls[j])
			}
		}

		for i := range g.fieldBalls {
			constrainToBin(&g.fieldBalls[i])
		}
	}

	for i := range g.fieldBalls {
		if g.fieldBalls[i].v.Length() < restSpeed {
			g.fieldBalls[i].v = Vector{}
		}
	}
}

func resolveBallCollision(a, b *Ball) {
	normal := VectorSub(b.p, a.p)
	radii := a.r + b.r
	if VectorDot(normal, normal) >= radii*radii {
		return
	}

	distance := normal.Length()
	if distance == 0 {
		// Balls can be dropped at exactly the same position. Pick a stable
		// separation axis instead of dividing by zero.
		normal = Vector{x: 1}
	} else {
		normal.DivScalar(distance)
	}

	// Equal density means mass is proportional to the area of each ball.
	invA, invB := 1/(a.r*a.r), 1/(b.r*b.r)
	overlap := (radii - distance) / (invA + invB)
	a.p.Sub(VectorMulScalar(normal, overlap*invA))
	b.p.Add(VectorMulScalar(normal, overlap*invB))

	closingSpeed := VectorDot(VectorSub(b.v, a.v), normal)
	if closingSpeed < 0 {
		impulse := -(1 + ballRestitution) * closingSpeed / (invA + invB)
		a.v.Sub(VectorMulScalar(normal, impulse*invA))
		b.v.Add(VectorMulScalar(normal, impulse*invB))
	}
}

func constrainToBin(ball *Ball) {
	left := binRect.p.x + ball.r
	right := binRect.p.x + binRect.w - ball.r
	floor := binRect.p.y + binRect.h - ball.r

	// Keep balls within the sides even above the rim, so tall piles can
	// still be played. There is no ceiling.
	if ball.p.x <= left {
		ball.p.x = left
		if ball.v.x < 0 {
			ball.v.x *= -wallRestitution
		}
	} else if ball.p.x >= right {
		ball.p.x = right
		if ball.v.x > 0 {
			ball.v.x *= -wallRestitution
		}
	}
	if ball.p.y >= floor {
		ball.p.y = floor
		if ball.v.y > 0 {
			ball.v.y *= -wallRestitution
		}
	}
}
