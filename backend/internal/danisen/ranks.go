package danisen

import "fmt"

const (
	MinRank = 1
	MaxRank = 15
)

// RankInfo holds display metadata for a single Danisen rank boundary.
type RankInfo struct {
	Rank      int     `json:"rank"`
	Name      string  `json:"name"`
	MinRating float64 `json:"min_rating"`
	MaxRating float64 `json:"max_rating"` // -1 means unbounded
}

// RankFromRating returns the Danisen rank (1–15) for a Glicko-2 rating.
// Rank 1: <1100, Rank 2: 1100–1199, …, Rank 15: ≥2400.
func RankFromRating(rating float64) int {
	rank := int((rating-1000)/100) + 1
	if rank < MinRank {
		return MinRank
	}
	if rank > MaxRank {
		return MaxRank
	}
	return rank
}

// RankName returns the display name for a rank (e.g. "5th Dan").
func RankName(rank int) string {
	suffixes := map[int]string{1: "st", 2: "nd", 3: "rd"}
	suffix, ok := suffixes[rank]
	if !ok {
		suffix = "th"
	}
	return fmt.Sprintf("%d%s Dan", rank, suffix)
}

// RankThresholds returns the full rank boundary table for all 15 ranks.
func RankThresholds() []RankInfo {
	infos := make([]RankInfo, MaxRank)
	for r := MinRank; r <= MaxRank; r++ {
		minRating := float64(1000 + (r-1)*100)
		maxRating := float64(1000+r*100) - 1
		if r == MaxRank {
			maxRating = -1
		}
		infos[r-1] = RankInfo{
			Rank:      r,
			Name:      RankName(r),
			MinRating: minRating,
			MaxRating: maxRating,
		}
	}
	return infos
}
