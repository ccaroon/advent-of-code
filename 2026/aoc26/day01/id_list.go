package day01

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
)

type IdList []int

type idCount struct {
	id    int
	count int
}

func NewIdList(ids []string) IdList {
	idCount := len(ids)

	idList := make(IdList, idCount)

	for idx, idNum := range ids {
		idList[idx], _ = strconv.Atoi(idNum)
	}

	return idList
}

func (list *IdList) FindMostCommon(nMostCommon int) []int {
	var mcIds []int = make([]int, nMostCommon)
	var countMap map[int]idCount = make(map[int]idCount)

	// Count number of each ID
	for idx := 0; idx < len(*list); idx++ {
		id := []int(*list)[idx]

		if idC, exists := countMap[id]; exists {
			idC.count += 1
			countMap[id] = idC
		} else {
			countMap[id] = idCount{id: id, count: 1}
		}
	}

	// Find the top/most common `count` IDs
	idCList := slices.Collect(maps.Values(countMap))
	slices.SortFunc(idCList, func(a, b idCount) int {
		return cmp.Compare(a.count, b.count)
	})

	cLen := len(idCList)
	for idx := range nMostCommon {
		mcIds[idx] = idCList[cLen-idx-1].id
	}

	return mcIds
}
