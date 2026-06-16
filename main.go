package main

import (
	"slices"
	"strings"
)

type Player struct {
	Name    string
	Goals   int
	Misses  int
	Assists int
	Rating  float64
}

// (Голы + Помощь / 2) / Промахи
func (p Player) calculateRating() float64 {
	k := float64(p.Goals) + float64(p.Assists)/2
	if p.Misses == 0 {
		return k
	}
	return k / float64(p.Misses)
}

func NewPlayer(name string, goals, misses, assists int) Player {
	p := Player{Name: name, Goals: goals, Misses: misses, Assists: assists}
	p.Rating = p.calculateRating()
	return p
}

func goalsSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if a.Goals != b.Goals {
			if a.Goals > b.Goals {
				return -1
			} else {
				return 1
			}
		} else {
			return strings.Compare(a.Name, b.Name)
		}
	})
	return players
}

func ratingSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if a.Rating != b.Rating {
			if a.Rating > b.Rating {
				return -1
			} else {
				return 1
			}
		} else {
			return strings.Compare(a.Name, b.Name)
		}

	})
	return players
}

func gmSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if a.Misses == 0 && b.Misses != 0 {
			return -1
		} else if a.Misses != 0 && b.Misses == 0 {
			return 1
		}
		kA := float64(a.Goals) / float64(a.Misses)
		kB := float64(b.Goals) / float64(b.Misses)
		if a.Misses != 0 && b.Misses != 0 && kA != kB {
			if kA > kB {
				return -1
			} else {
				return 1
			}
		} else {
			return strings.Compare(a.Name, b.Name)
		}

	})
	return players
}
