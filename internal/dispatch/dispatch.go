package dispatch

import (
	"errors"
	"sort"
)

var (
	ErrInvalidInput         = errors.New("load and generator values must be valid")
	ErrInsufficientCapacity = errors.New("declared generation capacity is insufficient")
)

type Generator struct {
	Name            string
	CapacityKW      int64
	CostCentsPerKWh int64
}

type Allocation struct {
	Generator string
	LoadKW    int64
}

func Plan(loadKW int64, generators []Generator) ([]Allocation, error) {
	if loadKW <= 0 || len(generators) == 0 {
		return nil, ErrInvalidInput
	}
	ordered := append([]Generator(nil), generators...)
	seen := make(map[string]bool, len(ordered))
	for _, generator := range ordered {
		if generator.Name == "" || seen[generator.Name] ||
			generator.CapacityKW < 0 || generator.CostCentsPerKWh < 0 {
			return nil, ErrInvalidInput
		}
		seen[generator.Name] = true
	}
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].CostCentsPerKWh == ordered[j].CostCentsPerKWh {
			return ordered[i].Name < ordered[j].Name
		}
		return ordered[i].CostCentsPerKWh < ordered[j].CostCentsPerKWh
	})
	remaining := loadKW
	allocations := make([]Allocation, 0, len(ordered))
	for _, generator := range ordered {
		if remaining == 0 {
			break
		}
		allocated := min(remaining, generator.CapacityKW)
		if allocated > 0 {
			allocations = append(allocations, Allocation{Generator: generator.Name, LoadKW: allocated})
			remaining -= allocated
		}
	}
	if remaining > 0 {
		return nil, ErrInsufficientCapacity
	}
	return allocations, nil
}
