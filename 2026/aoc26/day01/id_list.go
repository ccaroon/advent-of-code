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

// Convert the IdList into a slice of `idCount` objects
// Then sort it by the `count` of each `id`
func (list *IdList) sort() []*idCount {
	var countMap map[int]*idCount = make(map[int]*idCount)

	// Count number of each ID
	for idx := 0; idx < len(*list); idx++ {
		id := []int(*list)[idx]

		// Make the value a combo of the id|number of that id
		if idC, exists := countMap[id]; exists {
			idC.count += 1
		} else {
			countMap[id] = &idCount{id: id, count: 1}
		}
	}

	// Convert map Values to slice & Sort it by idCount.count
	idCList := slices.Collect(maps.Values(countMap))
	slices.SortFunc(idCList, func(a, b *idCount) int {
		return cmp.Compare(a.count, b.count)
	})

	return idCList
}

func (list *IdList) FindLeastCommon(nLeastCommon int) []int {
	var lcIds []int = make([]int, nLeastCommon)

	sortedList := list.sort()

	for idx := range nLeastCommon {
		lcIds[idx] = sortedList[idx].id
	}

	return lcIds
}

func (list *IdList) FindMostCommon(nMostCommon int) []int {
	var mcIds []int = make([]int, nMostCommon)

	sortedList := list.sort()

	listLen := len(sortedList)
	for idx := range nMostCommon {
		mcIds[idx] = sortedList[listLen-idx-1].id
	}

	return mcIds
}
