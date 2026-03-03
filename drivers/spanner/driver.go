package spanner

import (
	"context"
	"fmt"

	"cloud.google.com/go/spanner"
	"github.com/incu6us/commitplan"
)

// Driver implements commitplan.Committer for Google Cloud Spanner.
type Driver struct {
	client *spanner.Client
}

// NewDriver creates a new Spanner driver.
func NewDriver(client *spanner.Client) *Driver {
	return &Driver{client: client}
}

// Apply extracts spanner.Mutations from the plan and applies them atomically.
func (d *Driver) Apply(ctx context.Context, plan *commitplan.Plan) error {
	if plan.IsEmpty() {
		return nil
	}

	mutations := make([]*spanner.Mutation, 0, len(plan.Mutations()))
	for _, m := range plan.Mutations() {
		sm, ok := m.SpannerMut.(*spanner.Mutation)
		if !ok {
			return fmt.Errorf("commitplan: expected *spanner.Mutation, got %T", m.SpannerMut)
		}
		mutations = append(mutations, sm)
	}

	_, err := d.client.Apply(ctx, mutations)
	return err
}
