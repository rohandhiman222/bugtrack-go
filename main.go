package main

import (
	"errors"
	"fmt"

	"github.com/rohandhiman222/bugtrack-go/bugtrack"
)

func main() {
	client := bugtrack.New(bugtrack.Config{
		APIKey:   "demo-api-key",
		Endpoint: "http://localhost:8081/events",
	})

	err := doPayment()

	if err != nil {
		sendErr := client.Notify(err)
		if sendErr != nil {
			fmt.Println("failed to send error:", sendErr)
		}
	}
}

func doPayment() error {
	return errors.New("payment failed")
}
