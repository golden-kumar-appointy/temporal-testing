package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"

	greeting "slo/internal/workflow"
	"slo/pkg/config"

	"go.temporal.io/sdk/client"
)

func main() {
	c, err := client.Dial(client.Options{
		HostPort:  config.TemporalHost,
		Namespace: config.Namespace,
	})
	if err != nil {
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	options := client.StartWorkflowOptions{
		ID:        "greeting-workflow",
		TaskQueue: config.TaskQueue,
	}

	ctx := context.Background()
	counter := 0
	for range 2000 {
		var wg sync.WaitGroup
		j := 500
		for range j {
			wg.Add(1)
			counter++
			go func(count int) {
				defer wg.Done()
				message := randomString(1000)
				startWorkflows(ctx, c, options, message, count)
			}(counter)
		}
		wg.Wait()
		log.Println(counter, "Workflows started")
	}
}

func startWorkflows(ctx context.Context, client client.Client, option client.StartWorkflowOptions, message string, value int) {
	option.ID = fmt.Sprintf("greeting-workflow-%d", value)
	_, err := client.ExecuteWorkflow(ctx, option, greeting.SayHelloWorkflow, message)
	if err != nil {
		log.Println("Unable to execute workflow", err)
	}

	if value%1000 == 0 {
		option.ID = fmt.Sprintf("error-workflow-%d", value)
		_, err := client.ExecuteWorkflow(ctx, option, greeting.ErrorWorkflow)
		if err != nil {
			log.Println("Unable to error execute workflow", err)
		}
	}
}

func randomString(length int) string {
	const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

	result := ""
	for range length {
		result += string(letters[rand.Intn(len(letters))])
	}
	return result
}
