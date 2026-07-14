package model

// --- BIP Blueprint planning layer (fork-owned; upstream never touches this file) ---
// Dedicated fork-owned file per MAINTENANCE.md: keeps BIP-only preset logic out of
// upstream-shared internal/model/presets.go to localize rebase collisions
// (judgment-day A-005/B-009 pattern, mirrors internal/model/types.go sentinel blocks).

// WithBIPPlanDefault appends ComponentBIPPlan to components if not already
// present. Used to make the BIP Blueprint planning layer part of the default
// full-gentleman install set without modifying upstream preset logic beyond a
// single sentinel-guarded call site.
func WithBIPPlanDefault(components []ComponentID) []ComponentID {
	for _, c := range components {
		if c == ComponentBIPPlan {
			return components
		}
	}
	return append(components, ComponentBIPPlan)
}
