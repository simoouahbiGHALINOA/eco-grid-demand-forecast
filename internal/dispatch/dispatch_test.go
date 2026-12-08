package dispatch

import (
	"errors"
	"reflect"
	"testing"
)

func TestPlanUsesLowestCostAndStableTieOrder(t *testing.T) {
	got, err := Plan(7, []Generator{
		{Name: "wind", CapacityKW: 4, CostCentsPerKWh: 2},
		{Name: "solar-b", CapacityKW: 3, CostCentsPerKWh: 1},
		{Name: "solar-a", CapacityKW: 3, CostCentsPerKWh: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []Allocation{{Generator: "solar-a", LoadKW: 3}, {Generator: "solar-b", LoadKW: 3}, {Generator: "wind", LoadKW: 1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Plan() = %#v, want %#v", got, want)
	}
}

func TestPlanRejectsInsufficientCapacity(t *testing.T) {
	_, err := Plan(5, []Generator{{Name: "small", CapacityKW: 2}})
	if !errors.Is(err, ErrInsufficientCapacity) {
		t.Fatalf("Plan() error = %v, want insufficient capacity", err)
	}
}
