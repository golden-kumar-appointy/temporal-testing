package greeting

import (
	"errors"
	"math/rand/v2"
	"time"

	greeting "slo/internal/activity"

	"go.temporal.io/sdk/workflow"
)

func SayHelloWorkflow(ctx workflow.Context, name string) (string, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 10,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var result string
	err := workflow.ExecuteActivity(ctx, greeting.Greet, name).Get(ctx, &result)
	if err != nil {
		return "", err
	}
	sleepTime := rand.Int32N(10)
	workflow.Sleep(ctx, time.Second*time.Duration(sleepTime))

	return result, nil
}

func ErrorWorkflow(ctx workflow.Context) error {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 10,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var result string
	err := workflow.ExecuteActivity(ctx, greeting.Greet, "Error").Get(ctx, &result)
	if err != nil {
		return err
	}

	sleepTime := rand.Int32N(10)
	workflow.Sleep(ctx, time.Second*time.Duration(sleepTime))

	return errors.New("workflow initent to fail")
}
