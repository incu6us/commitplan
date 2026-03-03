# CommitPlan

CommitPlan is a lightweight Go library for collecting database mutations and applying them atomically. It provides a driver-based architecture that decouples mutation planning from execution.

## Usage

```go
plan := commitplan.NewPlan()
plan.Add(&commitplan.Mutation{SpannerMut: spanner.Insert(...)})
plan.Add(&commitplan.Mutation{SpannerMut: spanner.Update(...)})

driver := spannerdriver.NewDriver(spannerClient)
if err := driver.Apply(ctx, plan); err != nil {
    log.Fatal(err)
}
```

## Drivers

- **Spanner** (`drivers/spanner`) — applies mutations via `spanner.Client.Apply`.
