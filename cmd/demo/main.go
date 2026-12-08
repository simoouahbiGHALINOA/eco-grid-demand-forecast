package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-grid-demand-forecast/internal/dispatch"
)

func main() {
	plan, err := dispatch.Plan(7, []dispatch.Generator{
		{Name: "solar", CapacityKW: 5, CostCentsPerKWh: 2},
		{Name: "gas", CapacityKW: 5, CostCentsPerKWh: 8},
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, allocation := range plan {
		fmt.Printf("%s: %d kW\n", allocation.Generator, allocation.LoadKW)
	}
}
