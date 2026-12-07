// Command lpstatic reads a module that is instrumented with go-air/lp and
// reports, for each step of its models, what the code that takes the step
// may change, beside what the model says and, with -trace, what a recording
// saw.
//
//	cd static
//	go run ./cmd/lpstatic -dir ../../.. ./internal/trigger/...
package main

import (
	"context"

	"github.com/scott-cotton/cli"
)

func main() {
	cli.MainContext(context.Background(), Command())
}
