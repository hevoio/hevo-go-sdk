// Command updateTransformationJob shows how to update transformation job with hevo-go.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/hevoio/hevo-go-sdk"
)

func main() {
	client := hevo.New(os.Getenv("HEVO_ACCESS_KEY"), os.Getenv("HEVO_SECRET_KEY"))
	if err := client.Region(os.Getenv("HEVO_REGION")); err != nil {
		log.Fatal(err)
	}

	hevo.Debug(true)

	response, err := client.UpdateTransformationJob().
		JobID(9).
		EnvironmentID(2).
		JobName("Build after sync").
		Trigger("ON_PIPELINE_SYNC").
		IntegrationIDs(42).
		DbtCommands("dbt build").
		RunSourceFreshness(false).
		GenerateDocsOnRun(true).
		Do(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", response)
}
