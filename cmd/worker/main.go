package main

import (
	"log"

	greetingAct "slo/internal/activity"
	greetingWf "slo/internal/workflow"
	"slo/pkg/config"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	c, err := client.Dial(client.Options{
		Namespace: config.Namespace,
		HostPort:  config.TemporalHost,
	})
	if err != nil {
		log.Println("config", config.Namespace, config.TemporalHost)
		log.Fatalln("Unable to create client", err)
	}
	defer c.Close()

	w := worker.New(c, config.TaskQueue, worker.Options{})

	w.RegisterWorkflow(greetingWf.SayHelloWorkflow)
	w.RegisterWorkflow(greetingWf.ErrorWorkflow)
	w.RegisterActivity(greetingAct.Greet)

	err = w.Run(worker.InterruptCh())
	if err != nil {
		log.Fatalln("Unable to start worker", err)
	}
}
