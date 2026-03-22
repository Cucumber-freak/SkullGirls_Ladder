package glicko2

import "math"

const (
	DefaultRating     = 1500.0
	DefaultRD         = 350.0
	DefaultVolatility = 0.06
	Tau               = 0.6      // system constant; controls volatility change over time
	ConvergenceEps    = 0.000001
	ScaleFactor       = 173.7178 // 400 / ln(10)
)

// Player holds a Glicko-2 rating state.
type Player struct {
	Rating     float64
	RD         float64
	Volatility float64
}

// Result represents one game outcome against an opponent.
type Result struct {
	Opponent Player
	Score    float64 // 1.0 = win, 0.5 = draw, 0.0 = loss
}

// scaledResult holds opponent data converted to Glicko-2 scale.
type scaledResult struct {
	mu    float64
	phi   float64
	score float64
}

// NewPlayer returns a player with default Glicko-2 starting values.
func NewPlayer() Player {
	return Player{
		Rating:     DefaultRating,
		RD:         DefaultRD,
		Volatility: DefaultVolatility,
	}
}

// Update applies one full rating period and returns the updated player.
// If results is empty, only the RD is inflated by the current volatility.
func Update(player Player, results []Result) Player {
	mu, phi := toGlicko2Scale(player.Rating, player.RD)
	sigma := player.Volatility

	if len(results) == 0 {
		// No games: inflate RD, leave rating and volatility unchanged.
		phiStar := math.Sqrt(phi*phi + sigma*sigma)
		rating, rd := fromGlicko2Scale(mu, phiStar)
		return Player{Rating: rating, RD: rd, Volatility: sigma}
	}

	scaled := make([]scaledResult, len(results))
	for i, r := range results {
		muj, phij := toGlicko2Scale(r.Opponent.Rating, r.Opponent.RD)
		scaled[i] = scaledResult{mu: muj, phi: phij, score: r.Score}
	}

	v := computeVariance(mu, scaled)
	delta := computeDelta(mu, scaled, v)
	sigmaPrime := computeNewVolatility(sigma, phi, delta, v)

	// Step 6: pre-rating-period RD.
	phiStar := math.Sqrt(phi*phi + sigmaPrime*sigmaPrime)

	// Step 7: new RD.
	phiPrime := 1.0 / math.Sqrt(1.0/(phiStar*phiStar)+1.0/v)

	// Step 8: new rating (reuse the sum from delta / v).
	sum := delta / v
	muPrime := mu + phiPrime*phiPrime*sum

	rating, rd := fromGlicko2Scale(muPrime, phiPrime)
	return Player{Rating: rating, RD: rd, Volatility: sigmaPrime}
}

// UpdateSingle is a convenience wrapper: player beats/loses to opponent with
// the given score (1.0 = player wins). Both players are updated and returned.
func UpdateSingle(player, opponent Player, score float64) (Player, Player) {
	updatedPlayer := Update(player, []Result{{Opponent: opponent, Score: score}})
	updatedOpponent := Update(opponent, []Result{{Opponent: player, Score: 1.0 - score}})
	return updatedPlayer, updatedOpponent
}

// toGlicko2Scale converts from Glicko scale to the internal Glicko-2 scale.
func toGlicko2Scale(rating, rd float64) (mu, phi float64) {
	mu = (rating - DefaultRating) / ScaleFactor
	phi = rd / ScaleFactor
	return
}

// fromGlicko2Scale converts from Glicko-2 scale back to Glicko scale.
func fromGlicko2Scale(mu, phi float64) (rating, rd float64) {
	rating = ScaleFactor*mu + DefaultRating
	rd = ScaleFactor * phi
	return
}

// g is the g(φ) function from the paper.
func g(phi float64) float64 {
	return 1.0 / math.Sqrt(1.0+3.0*phi*phi/(math.Pi*math.Pi))
}

// e is the E(μ, μⱼ, φⱼ) expected-score function.
func e(mu, muj, phij float64) float64 {
	return 1.0 / (1.0 + math.Exp(-g(phij)*(mu-muj)))
}

// computeVariance computes the estimated variance v (step 3).
func computeVariance(mu float64, results []scaledResult) float64 {
	var sum float64
	for _, r := range results {
		gj := g(r.phi)
		ej := e(mu, r.mu, r.phi)
		sum += gj * gj * ej * (1.0 - ej)
	}
	return 1.0 / sum
}

// computeDelta computes the estimated improvement delta (step 4).
func computeDelta(mu float64, results []scaledResult, variance float64) float64 {
	var sum float64
	for _, r := range results {
		sum += g(r.phi) * (r.score - e(mu, r.mu, r.phi))
	}
	return variance * sum
}

// computeNewVolatility runs the Illinois algorithm (step 5) to find σ'.
func computeNewVolatility(sigma, phi, delta, variance float64) float64 {
	alpha := math.Log(sigma * sigma) // a = ln(σ²)

	// f(x) as defined in the paper.
	f := func(x float64) float64 {
		ex := math.Exp(x)
		d2 := delta * delta
		p2v := phi*phi + variance + ex
		numerator := ex * (d2 - phi*phi - variance - ex)
		denominator := 2.0 * p2v * p2v
		return numerator/denominator - (x-alpha)/(Tau*Tau)
	}

	// Bracket: A is always ln(σ²). Find B such that f(A) and f(B) have opposite signs.
	A := alpha
	var B float64
	if delta*delta > phi*phi+variance {
		B = math.Log(delta*delta - phi*phi - variance)
	} else {
		// Search below A until f flips sign.
		k := 1.0
		for f(A-k*Tau) < 0 {
			k++
		}
		B = A - k*Tau
	}

	fA := f(A)
	fB := f(B)

	// Illinois (regula falsi with anti-stalling) iteration.
	for math.Abs(B-A) > ConvergenceEps {
		C := A + (A-B)*fA/(fB-fA)
		fC := f(C)
		if fC*fB <= 0 {
			A = B
			fA = fB
		} else {
			fA /= 2.0
		}
		B = C
		fB = fC
	}

	return math.Exp(A / 2.0)
}
