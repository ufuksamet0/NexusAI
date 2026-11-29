package store

// Atomic helpers — all take the memory lock internally.

func (m *Memory) AuditAppend(s string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Audit = append(m.Audit, s)
}

// TryReserve checks budget and reserves estimate. Returns true if ok.
func (m *Memory) TryReserve(budgetID string, estimateMicros int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.Budgets[budgetID]
	if !ok {
		return false
	}
	if b.SpentMicros+b.ReservedMicros+estimateMicros > b.LimitMicros {
		return false
	}
	b.ReservedMicros += estimateMicros
	m.Budgets[budgetID] = b
	return true
}

func (m *Memory) Reconcile(budgetID string, estimateMicros, actualMicros int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.Budgets[budgetID]
	if !ok {
		return
	}
	b.ReservedMicros -= estimateMicros
	if b.ReservedMicros < 0 {
		b.ReservedMicros = 0
	}
	b.SpentMicros += actualMicros
	m.Budgets[budgetID] = b
}

func (m *Memory) RecordUsage(e UsageEvent) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Usage = append(m.Usage, e)
}

func (m *Memory) RecordDecision(d RoutingDecision) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Decisions = append(m.Decisions, d)
}
