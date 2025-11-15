package collection

import (
	"golang.org/x/exp/slices"
)

type SortedSet struct {
	data []int
}

func (s *SortedSet) Add(val int) {
	if index := slices.Index(s.data, val); index != -1 {
		return
	}

	s.data = append(s.data, val)

	slices.Sort(s.data)
}

func (s *SortedSet) Remove(val int) {
	if index := slices.Index(s.data, val); index != -1 {
		s.data = append(s.data[:index], s.data[index+1:]...)
	}
}

func (s *SortedSet) Contains(val int) bool {
	return slices.Contains(s.data, val)
}

func (s *SortedSet) GetAll() []int {
	return s.data
}
