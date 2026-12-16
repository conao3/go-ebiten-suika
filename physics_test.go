package main

import (
	"math"
	"testing"
)

func checkNear(t *testing.T, got, want float32) {
	t.Helper()
	if math.IsNaN(float64(got)) || math.Abs(float64(got)-float64(want)) > 0.001 {
		t.Errorf("got %g, want %g", got, want)
	}
}

func radiusSequence(t *testing.T, radii ...float32) func() float32 {
	t.Helper()
	i := 0
	return func() float32 {
		if i >= len(radii) {
			t.Fatal("picked an unexpected radius")
		}
		radius := radii[i]
		i++
		return radius
	}
}

func TestVectorNormalize(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   Vector
		want Vector
	}{
		{"zero", Vector{}, Vector{}},
		{"ordinary", Vector{3, 4}, Vector{0.6, 0.8}},
		{"tiny", Vector{math.SmallestNonzeroFloat32, 0}, Vector{1, 0}},
		{"large", Vector{math.MaxFloat32, math.MaxFloat32}, Vector{0.70710677, 0.70710677}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			normalized := VectorNormalize(tc.in)
			checkNear(t, normalized.x, tc.want.x)
			checkNear(t, normalized.y, tc.want.y)
			inPlace := tc.in
			inPlace.Normalize()
			if inPlace != normalized {
				t.Errorf("Normalize() = %v, VectorNormalize() = %v", inPlace, normalized)
			}
		})
	}
}

func TestAimStaysInsideBinAndReverses(t *testing.T) {
	for _, tc := range []struct {
		name    string
		towards gameInput
		away    gameInput
		wantX   float32
		step    float32
	}{
		{"left", gameInput{left: true}, gameInput{right: true}, binRect.p.x + 10, aimAcceleration},
		{"right", gameInput{right: true}, gameInput{left: true}, binRect.p.x + binRect.w - 10, -aimAcceleration},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pick := radiusSequence(t, 10, 20)
			var g Game
			g.reset(pick)
			for range 200 {
				g.tick(tc.towards, pick)
			}
			checkNear(t, g.ball.p.x, tc.wantX)
			checkNear(t, g.BallHorizontalV, 0)

			g.tick(tc.away, pick)
			checkNear(t, g.ball.p.x, tc.wantX+tc.step)
			checkNear(t, g.BallHorizontalV, tc.step)

			g.tick(gameInput{}, pick)
			checkNear(t, g.ball.p.x, tc.wantX+tc.step)
			checkNear(t, g.BallHorizontalV, 0)
		})
	}
}

func TestDropUsesPreviewAndFitsLargerBallAtEdge(t *testing.T) {
	pick := radiusSequence(t, 5, 30, 15, 10)
	var g Game
	g.reset(pick)
	if g.ball.r != 5 || g.nextRadius != 30 {
		t.Fatalf("initial current/next radii = %g/%g, want 5/30", g.ball.r, g.nextRadius)
	}

	g.ball.p.x = binRect.p.x + g.ball.r
	g.tick(gameInput{drop: true}, pick)
	if len(g.fieldBalls) != 1 {
		t.Fatalf("dropped %d balls, want 1", len(g.fieldBalls))
	}
	checkNear(t, g.fieldBalls[0].p.x, binRect.p.x+5)
	checkNear(t, g.fieldBalls[0].r, 5)
	checkNear(t, g.ball.p.x, binRect.p.x+30)
	checkNear(t, g.ball.r, 30)
	checkNear(t, g.nextRadius, 15)

	g.tick(gameInput{drop: true}, pick)
	if len(g.fieldBalls) != 2 {
		t.Fatalf("dropped %d balls, want 2", len(g.fieldBalls))
	}
	checkNear(t, g.fieldBalls[1].r, 30)
	checkNear(t, g.ball.r, 15)
	checkNear(t, g.nextRadius, 10)
}

func TestRestartClearsRoundAndTakesPrecedenceOverDrop(t *testing.T) {
	pick := radiusSequence(t, 5, 10, 15, 20, 25)
	var g Game
	g.reset(pick)
	g.tick(gameInput{drop: true, right: true}, pick)
	g.tick(gameInput{restart: true, drop: true, right: true}, pick)

	if len(g.fieldBalls) != 0 || g.BallHorizontalV != 0 {
		t.Errorf("restart left %d field balls and aim velocity %g", len(g.fieldBalls), g.BallHorizontalV)
	}
	if g.ball != newBall(20) || g.nextRadius != 25 {
		t.Errorf("restart current/next = %v/%g, want centered 20 and preview 25", g.ball, g.nextRadius)
	}
}

func TestZeroValueGameInitializesCurrentAndPreview(t *testing.T) {
	pick := radiusSequence(t, 10, 20, 30)
	var g Game
	g.tick(gameInput{drop: true}, pick)

	if len(g.fieldBalls) != 1 || g.fieldBalls[0].r != 10 || g.ball.r != 20 || g.nextRadius != 30 {
		t.Errorf("first drop from zero value produced invalid round: %+v", g)
	}
}

func TestBallCollisionSeparatesCoincidentCenters(t *testing.T) {
	a := Ball{p: Vector{200, 100}, r: 10}
	b := a
	resolveBallCollision(&a, &b)

	checkNear(t, VectorLength(VectorSub(a.p, b.p)), 20)
	checkNear(t, (a.p.x+b.p.x)/2, 200)
	checkNear(t, a.p.y, 100)
	checkNear(t, b.p.y, 100)
	if a.v != (Vector{}) || b.v != (Vector{}) {
		t.Errorf("overlap without approach changed velocities: %v and %v", a.v, b.v)
	}
}

func TestBallCollisionOnApproachPreservesMomentum(t *testing.T) {
	a := Ball{p: Vector{180, 100}, v: Vector{4, 1}, r: 10}
	b := Ball{p: Vector{207, 100}, v: Vector{-1, 2}, r: 20}
	aMass, bMass := a.r*a.r, b.r*b.r
	initialMomentum := aMass*a.v.x + bMass*b.v.x
	closingSpeed := a.v.x - b.v.x

	resolveBallCollision(&a, &b)

	checkNear(t, b.p.x-a.p.x, a.r+b.r)
	checkNear(t, 180-a.p.x, 2.4) // The smaller ball absorbs 4/5 of the correction.
	checkNear(t, aMass*a.v.x+bMass*b.v.x, initialMomentum)
	checkNear(t, b.v.x-a.v.x, closingSpeed*ballRestitution)
	checkNear(t, a.v.y, 1)
	checkNear(t, b.v.y, 2)
}

func TestBallCollisionDoesNotReverseSeparatingBalls(t *testing.T) {
	a := Ball{p: Vector{180, 100}, v: Vector{-2, 1}, r: 10}
	b := Ball{p: Vector{197, 100}, v: Vector{3, 2}, r: 10}
	wantA, wantB := a.v, b.v
	resolveBallCollision(&a, &b)
	if a.v != wantA || b.v != wantB {
		t.Errorf("separating velocities changed: got %v and %v, want %v and %v", a.v, b.v, wantA, wantB)
	}
	checkNear(t, b.p.x-a.p.x, a.r+b.r)
}

func TestBinResolvesContactsInwardAtEdges(t *testing.T) {
	left := binRect.p.x + 10
	right := binRect.p.x + binRect.w - 10
	floor := binRect.p.y + binRect.h - 10
	for _, tc := range []struct {
		name         string
		p, v         Vector
		wantP, wantV Vector
	}{
		{"exact left above rim", Vector{left, 30}, Vector{-5, 2}, Vector{left, 30}, Vector{2, 2}},
		{"right while moving inward", Vector{right + 1, 150}, Vector{-5, 0}, Vector{right, 150}, Vector{-5, 0}},
		{"floor and right simultaneously", Vector{right + 1, floor + 1}, Vector{5, 10}, Vector{right, floor}, Vector{-2, -4}},
		{"floor while moving upward", Vector{200, floor}, Vector{0, -10}, Vector{200, floor}, Vector{0, -10}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ball := Ball{p: tc.p, v: tc.v, r: 10}
			constrainToBin(&ball)
			checkNear(t, ball.p.x, tc.wantP.x)
			checkNear(t, ball.p.y, tc.wantP.y)
			checkNear(t, ball.v.x, tc.wantV.x)
			checkNear(t, ball.v.y, tc.wantV.y)
		})
	}
}

func TestFallingBallSettlesOnFloor(t *testing.T) {
	g := Game{fieldBalls: []Ball{newBall(10)}}
	for range 200 {
		g.stepPhysics()
	}
	ball := g.fieldBalls[0]
	checkNear(t, ball.p.x, width/2)
	checkNear(t, ball.p.y, binRect.p.y+binRect.h-ball.r)
	if ball.v != (Vector{}) {
		t.Errorf("ball did not settle: velocity = %v", ball.v)
	}
}

func TestRapidDropsKeepPhysicsFiniteAndContained(t *testing.T) {
	next := 0
	pick := func() float32 {
		radius := lstR[next%len(lstR)]
		next++
		return radius
	}
	var g Game
	g.reset(pick)
	for frame := range 360 {
		g.tick(gameInput{drop: frame < 180 && frame%6 == 0}, pick)
		for i, ball := range g.fieldBalls {
			for _, value := range []float32{ball.p.x, ball.p.y, ball.v.x, ball.v.y} {
				if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
					t.Fatalf("frame %d ball %d has non-finite position or velocity: %+v", frame, i, ball)
				}
			}
			if ball.p.x != clampAim(ball.p.x, ball.r) || ball.p.y+ball.r > binRect.p.y+binRect.h {
				t.Fatalf("frame %d ball %d escaped a side or floor: %+v", frame, i, ball)
			}
		}
	}
	if len(g.fieldBalls) != 30 {
		t.Errorf("dropped %d balls, want 30", len(g.fieldBalls))
	}
}
