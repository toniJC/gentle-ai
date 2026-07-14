package brand

// BrandPack is the (currently inert) contract for a brand's identity data:
// CLI name, display name, and data directory. It is a Path B scaffold for a
// possible future multi-brand build — modeled on the adapter-registry shape
// in internal/agents/registry.go — but there is no loader or selection
// logic yet. Nothing in the codebase reads BrandPack values at runtime; the
// live chokepoint constants (CLIName, DisplayName, DataDir, Tagline,
// SelfUpdateEnabled) declared in brand.go are what production code imports
// today. See design v2 §1 and the spec's Non-Goals section.
type BrandPack struct {
	CLIName     string
	DisplayName string
	DataDir     string
}

// BIP is the (inert) BrandPack value for this fork, mirroring the
// chokepoint constants. It exists purely as scaffolding; no production code
// references it yet.
var BIP = BrandPack{
	CLIName:     CLIName,
	DisplayName: DisplayName,
	DataDir:     DataDir,
}
