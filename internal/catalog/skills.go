package catalog

import "github.com/gentleman-programming/gentle-ai/internal/model"

type Skill struct {
	ID       model.SkillID
	Name     string
	Category string
	Priority string
}

var mvpSkills = []Skill{
	// SDD skills
	{ID: model.SkillSDDInit, Name: "sdd-init", Category: "sdd", Priority: "p0"},

	{ID: model.SkillSDDApply, Name: "sdd-apply", Category: "sdd", Priority: "p0"},
	{ID: model.SkillSDDVerify, Name: "sdd-verify", Category: "sdd", Priority: "p0"},
	{ID: model.SkillSDDExplore, Name: "sdd-explore", Category: "sdd", Priority: "p0"},
	{ID: model.SkillSDDPropose, Name: "sdd-propose", Category: "sdd", Priority: "p0"},
	{ID: model.SkillSDDSpec, Name: "sdd-spec", Category: "sdd", Priority: "p0"},
	{ID: model.SkillSDDDesign, Name: "sdd-design", Category: "sdd", Priority: "p0"},
	{ID: model.SkillSDDTasks, Name: "sdd-tasks", Category: "sdd", Priority: "p0"},
	{ID: model.SkillSDDArchive, Name: "sdd-archive", Category: "sdd", Priority: "p0"},
	{ID: model.SkillSDDOnboard, Name: "sdd-onboard", Category: "sdd", Priority: "p0"},
	// Foundation skills
	{ID: model.SkillGoTesting, Name: "go-testing", Category: "testing", Priority: "p0"},
	{ID: model.SkillCreator, Name: "skill-creator", Category: "workflow", Priority: "p0"},
	{ID: model.SkillImprover, Name: "skill-improver", Category: "workflow", Priority: "p0"},
	{ID: model.SkillJudgmentDay, Name: "judgment-day", Category: "workflow", Priority: "p0"},
	{ID: model.SkillBranchPR, Name: "branch-pr", Category: "workflow", Priority: "p0"},
	{ID: model.SkillIssueCreation, Name: "issue-creation", Category: "workflow", Priority: "p0"},
	{ID: model.SkillSkillRegistry, Name: "skill-registry", Category: "workflow", Priority: "p0"},
	// Sustainable review skills
	{ID: model.SkillChainedPR, Name: "chained-pr", Category: "workflow", Priority: "p0"},
	{ID: model.SkillCognitiveDoc, Name: "cognitive-doc-design", Category: "workflow", Priority: "p0"},
	{ID: model.SkillCommentWriter, Name: "comment-writer", Category: "workflow", Priority: "p0"},
	{ID: model.SkillWorkUnitCommits, Name: "work-unit-commits", Category: "workflow", Priority: "p0"},
	// BIP Blueprint planning-layer skills (opt-in only; NOT in any preset —
	// listed here so CLI `--skills bip-plan-*` is accepted by normalizeSkills).
	{ID: model.SkillBIPPlanOnboard, Name: "bip-plan-onboard", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanBrief, Name: "bip-plan-brief", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanPRFAQ, Name: "bip-plan-prfaq", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanResearchMarket, Name: "bip-plan-research-market", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanResearchDomain, Name: "bip-plan-research-domain", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanResearchTechnical, Name: "bip-plan-research-technical", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanPRDCreate, Name: "bip-plan-prd-create", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanPRDEdit, Name: "bip-plan-prd-edit", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanPRDValidate, Name: "bip-plan-prd-validate", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanUXFlows, Name: "bip-plan-ux-flows", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanUXJourneys, Name: "bip-plan-ux-journeys", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanUXValidate, Name: "bip-plan-ux-validate", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanEpicsStories, Name: "bip-plan-epics-stories", Category: "bip-plan", Priority: "p2"},
	{ID: model.SkillBIPPlanIntake, Name: "bip-plan-intake", Category: "bip-plan", Priority: "p2"},
}

func MVPSkills() []Skill {
	skills := make([]Skill, len(mvpSkills))
	copy(skills, mvpSkills)
	return skills
}
