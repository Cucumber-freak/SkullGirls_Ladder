package glicko2

import (
	"math"
	"testing"
)

// Paper example from Glickman (2012): http://www.glicko.net/glicko/glicko2.pdf
// Player: r=1500, RD=200, σ=0.06
// Opponents: {1400,30,win}, {1550,100,loss}, {1700,300,loss}
// Expected: r≈1464.06, RD≈151.52, σ≈0.05999
func TestUpdate_PaperExample(t *testing.T) {
	player := Player{Rating: 1500, RD: 200, Volatility: 0.06}
	results := []Result{
		{Opponent: Player{Rating: 1400, RD: 30, Volatility: DefaultVolatility}, Score: 1.0},
		{Opponent: Player{Rating: 1550, RD: 100, Volatility: DefaultVolatility}, Score: 0.0},
		{Opponent: Player{Rating: 1700, RD: 300, Volatility: DefaultVolatility}, Score: 0.0},
	}

	got := Update(player, results)

	if math.Abs(got.Rating-1464.06) > 0.01 {
		t.Errorf("Rating: want ≈1464.06, got %.4f", got.Rating)
	}
	if math.Abs(got.RD-151.52) > 0.01 {
		t.Errorf("RD: want ≈151.52, got %.4f", got.RD)
	}
	if math.Abs(got.Volatility-0.05999) > 0.00001 {
		t.Errorf("Volatility: want ≈0.05999, got %.6f", got.Volatility)
	}
}

// When there are no results, rating and volatility stay the same; RD increases.
func TestUpdate_NoResults(t *testing.T) {
	player := Player{Rating: 1500, RD: 200, Volatility: 0.06}
	got := Update(player, nil)

	if got.Rating != player.Rating {
		t.Errorf("Rating should be unchanged; got %.4f", got.Rating)
	}
	if got.Volatility != player.Volatility {
		t.Errorf("Volatility should be unchanged; got %.6f", got.Volatility)
	}
	expectedRD := math.Sqrt(200*200 + 0.06*0.06*ScaleFactor*ScaleFactor)
	// RD is inflated via phi* = sqrt(phi^2 + sigma^2) then back-converted.
	// More directly: RD' = sqrt(RD^2 + (sigma*ScaleFactor)^2) only approximately;
	// exact value comes from fromGlicko2Scale(phiStar).
	phiStar := math.Sqrt((200/ScaleFactor)*(200/ScaleFactor) + 0.06*0.06)
	_, expectedRDExact := fromGlicko2Scale(0, phiStar)
	_ = expectedRD
	if math.Abs(got.RD-expectedRDExact) > 0.001 {
		t.Errorf("RD: want %.4f, got %.4f", expectedRDExact, got.RD)
	}
	if got.RD <= player.RD {
		t.Errorf("RD should increase when no games are played")
	}
}

// UpdateSingle: winner's rating goes up, loser's rating goes down.
func TestUpdateSingle_DirectionCorrect(t *testing.T) {
	p1 := Player{Rating: 1500, RD: 200, Volatility: 0.06}
	p2 := Player{Rating: 1500, RD: 200, Volatility: 0.06}

	up1, up2 := UpdateSingle(p1, p2, 1.0) // p1 wins

	if up1.Rating <= p1.Rating {
		t.Errorf("Winner's rating should increase; got %.4f (was %.4f)", up1.Rating, p1.Rating)
	}
	if up2.Rating >= p2.Rating {
		t.Errorf("Loser's rating should decrease; got %.4f (was %.4f)", up2.Rating, p2.Rating)
	}
}

// NewPlayer returns the expected defaults.
func TestNewPlayer(t *testing.T) {
	p := NewPlayer()
	if p.Rating != DefaultRating {
		t.Errorf("Rating: want %.1f, got %.1f", DefaultRating, p.Rating)
	}
	if p.RD != DefaultRD {
		t.Errorf("RD: want %.1f, got %.1f", DefaultRD, p.RD)
	}
	if p.Volatility != DefaultVolatility {
		t.Errorf("Volatility: want %.2f, got %.2f", DefaultVolatility, p.Volatility)
	}
}

// Scale conversion round-trips exactly.
func TestScaleRoundTrip(t *testing.T) {
	rating, rd := 1650.0, 120.0
	mu, phi := toGlicko2Scale(rating, rd)
	r2, rd2 := fromGlicko2Scale(mu, phi)
	if math.Abs(r2-rating) > 1e-9 {
		t.Errorf("rating round-trip: want %.4f, got %.4f", rating, r2)
	}
	if math.Abs(rd2-rd) > 1e-9 {
		t.Errorf("RD round-trip: want %.4f, got %.4f", rd, rd2)
	}
}
