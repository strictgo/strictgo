package adapters

import "sort"

type input []int

func (values input) Len() int           { return len(values) }
func (values input) Less(i, j int) bool { return values[i] < values[j] }
func (values input) Swap(i, j int)      { values[i], values[j] = values[j], values[i] }

func checkInput(values input) bool {
	return sort.IsSorted(values)
}
