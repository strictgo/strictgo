package adapters

import "sort"

type shared []int

func (values shared) Len() int           { return len(values) }
func (values shared) Less(i, j int) bool { return values[i] < values[j] }
func (values shared) Swap(i, j int)      { values[i], values[j] = values[j], values[i] }

func checkShared(values []int) bool {
	return sort.IsSorted(shared(values))
}
