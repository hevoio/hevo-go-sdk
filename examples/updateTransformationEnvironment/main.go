// Command updateTransformationEnvironment shows how to update transformation environment with hevo-go.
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

	response, err := client.UpdateTransformationEnvironment().
		ProjectID(3).
		EnvironmentID(2).
		Name("Prod").
		Type("PRODUCTION").
		UseCustomBranch(true).
		CustomBranchName("release").
		DefaultSchema("analytics").
		DestinationID(7).
		Do(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", response)
}
