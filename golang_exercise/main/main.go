package main

import (
	"fmt"
	"log"

	"github.com/customerio/customerio_challenge/processor"
	"github.com/customerio/customerio_challenge/utils"
)

func main() {
	inFile, outFile, verifyFile := utils.ParseFlags()
	ctx, cancel := utils.SetupSignalContext()
	defer cancel()

	users := processor.ProcessInput(ctx, *inFile)
	processor.WriteSummary(users, *outFile)

	fmt.Printf("Summary written to %s\n", *outFile)

	if *verifyFile != "" {
		if err := utils.Validate(*outFile, *verifyFile); err != nil {
			log.Fatalf("Verification failed: %v", err)
		}
		fmt.Println("Output matches verification file.")
	}
}