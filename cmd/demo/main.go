package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-aerospace-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "flight-event", Priority: 5},
		{ID: "secondary", Action: "flight-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Aerospace operations: %v\n", result.Accepted)
}
