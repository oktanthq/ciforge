// Inspect a CircleCI pipeline and its workflows without starting a build.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	cci "github.com/oktanthq/ciforge/provider/circleci"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("usage: go run ./examples/circleci <project-slug> <pipeline-number>")
	}
	number, err := strconv.Atoi(os.Args[2])
	if err != nil || number <= 0 {
		log.Fatal("pipeline number must be a positive integer")
	}
	token := os.Getenv("CIRCLECI_TOKEN")
	if token == "" {
		log.Fatal("set CIRCLECI_TOKEN before running this example")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	err = report(ctx, cci.New(token), os.Args[1], number)
	cancel()
	if err != nil {
		log.Fatal(err)
	}
}

func report(ctx context.Context, client *cci.Client, slug string, number int) error {
	// The project uses a pipeline number, but the workflow endpoint needs its ID.
	pipeline, err := client.GetPipelineByNumber(ctx, slug, number)
	if err != nil {
		return err
	}
	workflows, err := client.ListPipelineWorkflows(ctx, pipeline.ID)
	if err != nil {
		return err
	}

	fmt.Printf("Pipeline #%d: %s\n", pipeline.Number, pipeline.State)
	if len(workflows) == 0 {
		fmt.Println("No workflows returned.")
	}
	for _, workflow := range workflows {
		fmt.Printf("  %s: %s\n", workflow.Name, workflow.Status)
	}
	return nil
}
