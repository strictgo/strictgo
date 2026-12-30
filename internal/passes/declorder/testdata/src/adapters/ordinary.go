package adapters

import "sort"

type ordinary []int

func (values ordinary) Len() int           { return len(values) }
func (values ordinary) Less(i, j int) bool { return values[i] < values[j] }
func (values ordinary) Swap(i, j int)      { values[i], values[j] = values[j], values[i] }
func (values ordinary) Total() int         { return len(values) }

func checkOrdinary(values []int) bool {
	return sort.IsSorted(ordinary(values))
}
