package adapters

import "sort"

func sortPrimary(values []int) bool {
	return sort.IsSorted(entries(values))
}

type entries []int

func (values entries) Len() int           { return len(values) }
func (values entries) Less(i, j int) bool { return values[i] < values[j] }
func (values entries) Swap(i, j int)      { values[i], values[j] = values[j], values[i] }
