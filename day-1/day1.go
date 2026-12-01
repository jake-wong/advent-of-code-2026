package main

import (
	"cmp"
	"slices"
)

type Count struct {
	Id        int
	Frequency int
}

func MostCommonProduct(ids []int) int {
	mostCommonIds := GetMostCommonIds(ids)
	product := 1
	for _, id := range mostCommonIds {
		product *= id
	}

	return product
}

func GetMostCommonIds(ids []int) []int {
	freqMap := make(map[int]int)

	for _, id := range ids {
		freqMap[id]++
	}

	var counts []Count
	for id, freq := range freqMap {
		counts = append(counts, Count{Id: id, Frequency: freq})
	}

	slices.SortFunc(counts, func(a, b Count) int {
		return cmp.Compare(b.Frequency, a.Frequency)
	})

	var mostCommonIds []int
	for _, count := range counts {
		mostCommonIds = append(mostCommonIds, count.Id)
	}

	return mostCommonIds[0:3]
}

func LeastCommonProduct(ids []int) int {
	leastCommonIds := GetLeastCommonIds(ids)
	product := 1
	for _, id := range leastCommonIds {
		product *= id
	}

	return product
}

func GetLeastCommonIds(ids []int) []int {
	freqMap := make(map[int]int)

	for _, id := range ids {
		freqMap[id]++
	}

	var counts []Count
	for id, freq := range freqMap {
		counts = append(counts, Count{Id: id, Frequency: freq})
	}

	slices.SortFunc(counts, func(a, b Count) int {
		return cmp.Compare(a.Frequency, b.Frequency)
	})

	var leastCommonIds []int
	for _, count := range counts {
		leastCommonIds = append(leastCommonIds, count.Id)
	}

	return leastCommonIds[0:3]
}
