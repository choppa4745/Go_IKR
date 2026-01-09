package main

import (
	"fmt"
	"sort"
)

type BrainrotMeme struct {
	Name       string
	TrendLevel int
	Category   string
	Views      float64
}

func FindTopTrending(memes []BrainrotMeme, minViews float64) []BrainrotMeme {
	var result []BrainrotMeme

	for _, meme := range memes {
		if meme.Views > minViews {
			result = append(result, meme)
		}
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].TrendLevel > result[j].TrendLevel
	})

	return result
}

func CalculateCategoryImpact(memes []BrainrotMeme) map[string]float64 {
	impact := make(map[string]float64)

	for _, meme := range memes {
		impact[meme.Category] += meme.Views
	}

	return impact
}

func FilterByComplexCondition(memes []BrainrotMeme) []string {
	var names []string

	for _, meme := range memes {
		if meme.TrendLevel >= 7 ||
			(meme.Views > 50 && meme.Category == "Sigma") {
			names = append(names, meme.Name)
		}
	}

	return names
}

func main() {
	memes := []BrainrotMeme{
		{"Subo Awakening", 8, "Subo Bratik", 42.5},
		{"TUNTUN Absolute", 9, "TUNTUNTUNSAHUR", 61.3},
		{"Sigma Walk 4K", 6, "Sigma", 88.0},
		{"Skibidi Overlord", 10, "Skibidi", 120.7},
		{"Mewing Tutorial", 5, "Mewing", 33.2},
		{"Sigma Chill", 7, "Sigma", 45.0},
		{"Random Brainrot", 4, "Other", 15.6},
	}

	fmt.Printf("Топ трендовых мемов (просмотры > %d):", 40)
	top := FindTopTrending(memes, 40)
	for _, meme := range top {
		fmt.Printf("\n- %s | Trend: %d | Views: %.1fM\n",
			meme.Name, meme.TrendLevel, meme.Views)
	}

	fmt.Println("\nВлияние категорий:")
	impact := CalculateCategoryImpact(memes)
	for category, views := range impact {
		fmt.Printf("- %s: %.1fM просмотров\n", category, views)
	}

	fmt.Println("\nМемы, прошедшие сложный фильтр:")
	filtered := FilterByComplexCondition(memes)
	for _, name := range filtered {
		fmt.Println("-", name)
	}
}
