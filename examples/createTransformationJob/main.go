// Command createTransformationJob shows how to create transformation job with hevo-go.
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

	response, err := client.CreateTransformationJob().
		ProjectID(3).
		EnvironmentID(2).
		JobName("Nightly build").
		JobType("DEPLOY").
		Trigger("SCHEDULED").
		Schedule(hevo.NewTransformationSchedule().ScheduleType("TIME_OF_DAY").RunAt("02:30")).
		DbtCommands("dbt build").
		RunSourceFreshness(false).
		GenerateDocsOnRun(true).
		Do(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", response)
}
