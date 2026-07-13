package tools

import (
	"context"
	"opsdoctor/pkg/models"
)

// Tool defines the interface that all checkers must implement.
type Tool interface {
	Name() string
	Validate(input models.Input) error
	Run(ctx context.Context, input models.Input, events chan<- models.Event) (models.Result, error)
}
