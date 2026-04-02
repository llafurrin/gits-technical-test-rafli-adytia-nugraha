package main

import (
	"fmt"
	"sort"
)

func denseRanking(scores []int, gitsScores []int) []int {
	// Hapus duplikat menggunakan map
	unique := map[int]bool{}
	for _, s := range scores {
		unique[s] = true
	}

	// Masukkan ke slice lalu urutkan secara descending
	ranked := []int{}
	for s := range unique {
		ranked = append(ranked, s)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(ranked)))

	// Cari ranking tiap skor GITS
	result := []int{}
	for _, g := range gitsScores {
		rank := 1
		for _, s := range ranked {
			if g < s {
				rank++
			} else {
				break
			}
		}
		result = append(result, rank)
	}

	return result
}

func main() {
	// Input 1
	scores1 := []int{100, 100, 50, 40, 40, 20, 10}
	gits1 := []int{5, 25, 50, 120}
	fmt.Println("Input 1:", denseRanking(scores1, gits1))

	// Input 2
	scores2 := []int{90, 80, 70, 70, 60}
	gits2 := []int{65, 75, 90}
	fmt.Println("Input 2:", denseRanking(scores2, gits2))

	// Input 3
	scores3 := []int{50, 40, 30, 20, 10}
	gits3 := []int{5, 30, 55}
	fmt.Println("Input 3:", denseRanking(scores3, gits3))
}