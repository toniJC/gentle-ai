package model

type AgentID string

const (
	AgentClaudeCode    AgentID = "claude-code"
	AgentOpenCode      AgentID = "opencode"
	AgentKilocode      AgentID = "kilocode"
	AgentGeminiCLI     AgentID = "gemini-cli"
	AgentCursor        AgentID = "cursor"
	AgentVSCodeCopilot AgentID = "vscode-copilot"
	AgentCodex         AgentID = "codex"
	AgentAntigravity   AgentID = "antigravity"
	AgentWindsurf      AgentID = "windsurf"
	AgentKimi          AgentID = "kimi"
	AgentQwenCode      AgentID = "qwen-code"
	AgentKiroIDE       AgentID = "kiro-ide"
	AgentOpenClaw      AgentID = "openclaw"
	AgentPi            AgentID = "pi"
	AgentTrae          AgentID = "trae-ide"
	AgentHermes        AgentID = "hermes"
)

// SupportTier indicates how fully an agent supports the Gentleman AI ecosystem.
// All current agents receive the full SDD orchestrator, skill files, MCP config,
// and system prompt injection. The tier is kept as metadata for display purposes.
type SupportTier string

const (
	// TierFull — the agent receives all ecosystem features: SDD orchestrator,
	// skill files, MCP servers, system prompt, and sub-agent delegation.
	TierFull SupportTier = "full"
)

type ComponentID string

const (
	ComponentEngram             ComponentID = "engram"
	ComponentSDD                ComponentID = "sdd"
	ComponentSkills             ComponentID = "skills"
	ComponentContext7           ComponentID = "context7"
	ComponentPersona            ComponentID = "persona"
	ComponentPermission         ComponentID = "permissions"
	ComponentGGA                ComponentID = "gga"
	ComponentTheme              ComponentID = "theme"
	ComponentClaudeTheme        ComponentID = "claude-theme"
	ComponentOpenCodeGentleLogo ComponentID = "opencode-gentle-logo"
)

// --- BIP Blueprint planning layer (additive; do not merge into block above) ---
// Dedicated trailing const block per design Rev 2 D6: keeps the ComponentBIPPlan
// addition isolated in its own hunk to localize rebase collisions
// (judgment-day A-005/B-009). Do NOT append this to the ComponentID block above.
const (
	ComponentBIPPlan ComponentID = "bip-plan"
)

type UninstallMode string

const (
	UninstallModePartial      UninstallMode = "partial"
	UninstallModeFull         UninstallMode = "full"
	UninstallModeFullRemove   UninstallMode = "full-remove"
	UninstallModeCleanInstall UninstallMode = "clean-install"
)

type EngramUninstallScope string

const (
	EngramUninstallScopeGlobal  EngramUninstallScope = "global"
	EngramUninstallScopeProject EngramUninstallScope = "project"
)

type SkillID string

const (
	SkillSDDInit         SkillID = "sdd-init"
	SkillSDDApply        SkillID = "sdd-apply"
	SkillSDDVerify       SkillID = "sdd-verify"
	SkillSDDExplore      SkillID = "sdd-explore"
	SkillSDDPropose      SkillID = "sdd-propose"
	SkillSDDSpec         SkillID = "sdd-spec"
	SkillSDDDesign       SkillID = "sdd-design"
	SkillSDDTasks        SkillID = "sdd-tasks"
	SkillSDDArchive      SkillID = "sdd-archive"
	SkillSDDOnboard      SkillID = "sdd-onboard"
	SkillGoTesting       SkillID = "go-testing"
	SkillCreator         SkillID = "skill-creator"
	SkillImprover        SkillID = "skill-improver"
	SkillJudgmentDay     SkillID = "judgment-day"
	SkillBranchPR        SkillID = "branch-pr"
	SkillIssueCreation   SkillID = "issue-creation"
	SkillSkillRegistry   SkillID = "skill-registry"
	SkillChainedPR       SkillID = "chained-pr"
	SkillCognitiveDoc    SkillID = "cognitive-doc-design"
	SkillCommentWriter   SkillID = "comment-writer"
	SkillWorkUnitCommits SkillID = "work-unit-commits"
)

// --- BIP Blueprint planning layer (additive; do not merge into blocks above) ---
// Dedicated trailing const block per design Rev 2 D6: keeps the 14 bip-plan-*
// SkillID additions isolated in their own hunk to localize rebase collisions
// (judgment-day A-005/B-009). Do NOT append these to the SkillID block above.
const (
	SkillBIPPlanOnboard           SkillID = "bip-plan-onboard"
	SkillBIPPlanBrief             SkillID = "bip-plan-brief"
	SkillBIPPlanPRFAQ             SkillID = "bip-plan-prfaq"
	SkillBIPPlanResearchMarket    SkillID = "bip-plan-research-market"
	SkillBIPPlanResearchDomain    SkillID = "bip-plan-research-domain"
	SkillBIPPlanResearchTechnical SkillID = "bip-plan-research-technical"
	SkillBIPPlanPRDCreate         SkillID = "bip-plan-prd-create"
	SkillBIPPlanPRDEdit           SkillID = "bip-plan-prd-edit"
	SkillBIPPlanPRDValidate       SkillID = "bip-plan-prd-validate"
	SkillBIPPlanUXFlows           SkillID = "bip-plan-ux-flows"
	SkillBIPPlanUXJourneys        SkillID = "bip-plan-ux-journeys"
	SkillBIPPlanUXValidate        SkillID = "bip-plan-ux-validate"
	SkillBIPPlanEpicsStories      SkillID = "bip-plan-epics-stories"
	SkillBIPPlanIntake            SkillID = "bip-plan-intake"
)

type PersonaID string

const (
	PersonaGentleman                 PersonaID = "gentleman"
	PersonaGentlemanNeutralArtifacts PersonaID = "gentleman-neutral-artifacts"
	PersonaNeutral                   PersonaID = "neutral"
	PersonaCustom                    PersonaID = "custom"
	PersonaBipper                    PersonaID = "bipper"
)

// SystemPromptStrategy defines how an agent's system prompt file is managed.
type SystemPromptStrategy int

const (
	// StrategyMarkdownSections uses <!-- gentle-ai:ID --> markers to inject sections
	// into an existing file without clobbering user content (Claude Code CLAUDE.md).
	StrategyMarkdownSections SystemPromptStrategy = iota
	// StrategyFileReplace replaces the entire system prompt file (OpenCode AGENTS.md).
	StrategyFileReplace
	// StrategyAppendToFile appends content to an existing system prompt file.
	StrategyAppendToFile
	// StrategyInstructionsFile writes a dedicated instructions file (e.g. .instructions.md).
	StrategyInstructionsFile
	// StrategyJinjaModules writes separate module files that are included into a
	// thin Jinja2 template (e.g. Kimi's KIMI.md).
	StrategyJinjaModules
	// StrategySteeringFile writes a Kiro steering file with inclusion: always frontmatter.
	StrategySteeringFile
)

// MCPStrategy defines how MCP server configs are written for an agent.
type MCPStrategy int

const (
	// StrategySeparateMCPFiles writes one JSON file per server in a dedicated directory
	// (e.g., ~/.claude/mcp/context7.json).
	StrategySeparateMCPFiles MCPStrategy = iota
	// StrategyMergeIntoSettings merges mcpServers into a settings.json file
	// (e.g., OpenCode, Gemini CLI).
	StrategyMergeIntoSettings
	// StrategyMCPConfigFile writes to a dedicated mcp.json config file (e.g., Cursor ~/.cursor/mcp.json).
	StrategyMCPConfigFile
	// StrategyTOMLFile writes MCP config to a TOML file (e.g., Codex ~/.codex/config.toml).
	StrategyTOMLFile
	// StrategyMergeIntoYAML merges MCP server blocks into a YAML config file using
	// comment-preserving hand-rolled helpers (e.g., Hermes ~/.hermes/config.yaml).
	StrategyMergeIntoYAML
)

type PresetID string

const (
	PresetFullGentleman PresetID = "full-gentleman"
	PresetEcosystemOnly PresetID = "ecosystem-only"
	PresetMinimal       PresetID = "minimal"
	PresetCustom        PresetID = "custom"
)

type SDDModeID string

const (
	SDDModeSingle SDDModeID = "single"
	SDDModeMulti  SDDModeID = "multi"
)

// SDDProfileStrategyID defines how sync handles OpenCode SDD profiles.
type SDDProfileStrategyID string

const (
	// SDDProfileStrategyGeneratedMulti is the default/backward-compatible mode:
	// named profiles coexist in opencode.json as suffixed agents and are detected
	// from sdd-orchestrator-{name} keys during regular sync.
	SDDProfileStrategyGeneratedMulti SDDProfileStrategyID = "generated-multi"
	// SDDProfileStrategyExternalSingleActive supports external profile managers
	// that keep profile state outside opencode.json and activate one runtime
	// profile without requiring a restart.
	SDDProfileStrategyExternalSingleActive SDDProfileStrategyID = "external-single-active"
)

type OpenCodeCommunityPluginID string

const (
	OpenCodePluginSubAgentStatusline OpenCodeCommunityPluginID = "sub-agent-statusline"
	OpenCodePluginSDDEngramManage    OpenCodeCommunityPluginID = "sdd-engram-plugin"
	OpenCodePluginGentleLogo         OpenCodeCommunityPluginID = "gentle-logo"
)

type CommunityToolID string

const (
	CommunityToolCodeGraph CommunityToolID = "codegraph"
)

// Profile represents a named SDD orchestrator configuration with model assignments.
// The default profile (Name="" or Name="default") maps to the base sdd-orchestrator.
// Named profiles generate sdd-orchestrator-{Name} + suffixed sub-agents.
type Profile struct {
	Name              string                     // e.g. "cheap", "premium"; empty = default
	OrchestratorModel ModelAssignment            // orchestrator model
	PhaseAssignments  map[string]ModelAssignment // key = phase name (e.g. "sdd-apply")
}

// TriggerEvent is the closed set of lifecycle moments the orchestrator is told
// to recognize. These are SEMANTIC moments honored by the AI orchestrator, not
// OS-level hooks. gentle-ai never fires them.
type TriggerEvent string

const (
	EventPreCommit    TriggerEvent = "pre-commit"
	EventPrePush      TriggerEvent = "pre-push"
	EventPrePR        TriggerEvent = "pre-pr"
	EventRelease      TriggerEvent = "release"
	EventPostSDDPhase TriggerEvent = "post-sdd-phase"
	EventOnCI         TriggerEvent = "on-ci"
	EventOnSchedule   TriggerEvent = "on-schedule"
)

// TriggerMode selects the routing wording for a binding in the 4R v2
// deterministic triage. "advisory" renders the everyday router (trivial diffs
// skip review; standard diffs run exactly ONE lens); "strong" renders a
// direct run directive whenever the condition matches. Neither mode is a hard
// gate: gentle-ai renders instruction text and never blocks the workflow.
type TriggerMode string

const (
	ModeAdvisory TriggerMode = "advisory"
	ModeStrong   TriggerMode = "strong"
)

// TriggerWhen is a structured, NON-evaluated condition. gentle-ai renders it to
// plain instruction text; the orchestrator interprets it. The vocabulary is
// deliberately tiny and documented so it cannot drift per agent.
type TriggerWhen struct {
	Always       bool     `json:"always,omitempty"`         // "on every occurrence"
	PathGlobs    []string `json:"path_globs,omitempty"`     // diff touches any of these
	MinDiffLines int      `json:"min_diff_lines,omitempty"` // diff exceeds N changed lines
	Phases       []string `json:"phases,omitempty"`         // for post-sdd-phase: design, apply, ...
	Combine      string   `json:"combine,omitempty"`        // "or" (default) | "and"
}

// TriggerBinding maps an event to one or more agents under a condition, with a
// recommendation strength and a one-line rationale rendered into the directive.
// On, When, Run, and Mode are REQUIRED. Reason is OPTIONAL and is the ONLY
// permitted optional binding field: it carries the per-binding token-budget
// justification and is rendered into the directive when present.
type TriggerBinding struct {
	On     TriggerEvent `json:"on"`
	When   TriggerWhen  `json:"when"`
	Run    []string     `json:"run"` // agent names: review-risk, judgment-day, etc.
	Mode   TriggerMode  `json:"mode"`
	Reason string       `json:"reason,omitempty"` // OPTIONAL — token-budget/why note; only optional binding field
}

// TriggerRuleSet is the whole declarative layer: the closed events catalog plus
// the ordered bindings. One set is rendered per agent.
type TriggerRuleSet struct {
	Events   []TriggerEvent   `json:"events"`
	Bindings []TriggerBinding `json:"bindings"`
}
