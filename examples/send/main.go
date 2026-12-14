// SPDX-License-Identifier: Apache-2.0

// Sends one reading every five seconds. Run it unchanged:
//
//	BOODSKAP_SPACE=<your Space address> BOODSKAP_TOKEN=<your Thing's token> go run ./examples/send
package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"time"

	"github.com/boodskap/boodskap-go"
)

func main() {
	thing, err := boodskap.Connect(os.Getenv("BOODSKAP_SPACE"), os.Getenv("BOODSKAP_TOKEN"),
		boodskap.WithOnProblem(func(problem error) { fmt.Println("Not sent:", problem) }))
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	once := len(os.Args) > 1 && os.Args[1] == "--once"
	for {
		temperature := math.Round((20+rand.Float64()*5)*10) / 10
		thing.Send(map[string]any{"temperature": temperature})
		fmt.Println("queued", temperature)
		if once {
			break
		}
		time.Sleep(5 * time.Second)
	}
	thing.Flush()
}
