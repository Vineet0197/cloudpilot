package outbound

import (
	"context"
	"testing"
)

type actionExecutorStub struct{}

func (actionExecutorStub) DryRun(context.Context, ActionExecutionRequest) (ActionExecutionResult, error) {
	return ActionExecutionResult{}, nil
}

func (actionExecutorStub) Execute(context.Context, ActionExecutionRequest) (ActionExecutionResult, error) {
	return ActionExecutionResult{}, nil
}

func TestActionExecutorContract(t *testing.T) {
	var _ ActionExecutor = actionExecutorStub{}
}
