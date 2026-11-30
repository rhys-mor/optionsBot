type Position struct {
	ID           string
	Instrument   string
	Size         float64
	EntryPrice   float64
	TriggerReason string
	// ... other fields ...
	// StopCapPrice, if non‑zero, limits the price used when a deferred
	// stop‑loss is finally executed.
	StopCapPrice float64
}