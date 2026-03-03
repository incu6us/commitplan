package commitplan

// Mutation wraps a database mutation.
type Mutation struct {
	SpannerMut interface{} // holds *spanner.Mutation at runtime
}

// Plan collects mutations for atomic application.
type Plan struct {
	mutations []*Mutation
}

// NewPlan creates a new empty Plan.
func NewPlan() *Plan {
	return &Plan{}
}

// Add appends a mutation to the plan.
func (p *Plan) Add(m *Mutation) {
	if m != nil {
		p.mutations = append(p.mutations, m)
	}
}

// Mutations returns all mutations in the plan.
func (p *Plan) Mutations() []*Mutation {
	return p.mutations
}

// IsEmpty returns true if the plan has no mutations.
func (p *Plan) IsEmpty() bool {
	return len(p.mutations) == 0
}
