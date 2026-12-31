package services

import (
	"bytes"
	"context"
	"log"
	"os"
	"time"

	"evals.local/shared/core/domain"
	"evals.local/shared/core/ports"
	sharedsvc "evals.local/shared/core/services"
)

// SeedDemoData populates a rich initial multi-role organization when the database is empty.
func SeedDemoData(ctx context.Context, store ports.DatastorePort, hasher ports.PasswordHasher, storage ports.FileStoragePort) error {
	count, err := store.CountUsers(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		ensureComposableTemplatesForApex(ctx, store, storage)
		return nil
	}

	pwAdmin, _ := hasher.Hash("admin123")
	pwMgr, _ := hasher.Hash("manager123")
	pwAnalyst, _ := hasher.Hash("analyst123")
	pwViewer, _ := hasher.Hash("viewer123")

	admin := &domain.User{ID: "usr_demo_admin", Email: "admin@apex.io", Username: "admin", Name: "Elena Vance (Org Admin)", PasswordHash: pwAdmin, EmailVerified: true, GlobalRole: domain.GlobalRoleUser}
	mgr := &domain.User{ID: "usr_demo_mgr", Email: "manager@apex.io", Username: "manager", Name: "Marcus Chen (Client Manager)", PasswordHash: pwMgr, EmailVerified: true, GlobalRole: domain.GlobalRoleUser}
	analyst := &domain.User{ID: "usr_demo_analyst", Email: "analyst@apex.io", Username: "analyst", Name: "Priya Nair (Procurement Analyst)", PasswordHash: pwAnalyst, EmailVerified: true, GlobalRole: domain.GlobalRoleUser}
	viewer := &domain.User{ID: "usr_demo_viewer", Email: "viewer@apex.io", Username: "viewer", Name: "Liam O'Connor (Auditor Viewer)", PasswordHash: pwViewer, EmailVerified: true, GlobalRole: domain.GlobalRoleUser}

	for _, u := range []*domain.User{admin, mgr, analyst, viewer} {
		if err := store.CreateUser(ctx, u); err != nil {
			return err
		}
	}

	org := &domain.Organization{
		ID:                "org_apex_partners",
		Name:              "Apex Procurement Advisory",
		Slug:              "apex-procurement",
		OwnerID:           admin.ID,
		AllowedSSODomains: []string{"apex.io"},
	}
	if err := store.CreateOrganization(ctx, org, domain.OrgRoleAdmin); err != nil {
		return err
	}
	_ = store.UpsertOrgMember(ctx, org.ID, mgr.ID, domain.OrgRoleClientManager)
	_ = store.UpsertOrgMember(ctx, org.ID, analyst.ID, domain.OrgRoleAnalyst)
	_ = store.UpsertOrgMember(ctx, org.ID, viewer.ID, domain.OrgRoleViewer)

	finTeam := &domain.Team{
		ID:          "team_fintech_desk",
		OrgID:       org.ID,
		Name:        "FinTech Deal Desk",
		Description: "Manages banking, custody, and payment infrastructure procurements.",
		MemberIDs:   []string{admin.ID, mgr.ID, analyst.ID},
	}
	healthTeam := &domain.Team{
		ID:          "team_healthcare_pod",
		OrgID:       org.ID,
		Name:        "Healthcare & BioTech Desk",
		Description: "Clinical SaaS and HIPAA-regulated procurement advisory.",
		MemberIDs:   []string{admin.ID, analyst.ID},
	}
	_ = store.CreateTeam(ctx, finTeam)
	_ = store.CreateTeam(ctx, healthTeam)

	// Base Rules
	baseRules := []*domain.BaseRule{
		{
			ID:          "brl_evidence",
			OrgID:       org.ID,
			Title:       "Evidence-Backed Scoring Discipline",
			Instruction: "Quantify every risk claim against company metrics (certifications, debt-to-equity, cash runway, market years). Never extrapolate unverified compliance claims.",
			Dimension:   domain.DimensionAll,
			Priority:    1,
			Enabled:     true,
		},
		{
			ID:          "brl_continuity",
			OrgID:       org.ID,
			Title:       "Vendor Continuity & Single-Point-of-Failure Check",
			Instruction: "Flag dependencies on bridge financing or sub-12-month liquidity cushions as critical operational continuity risks.",
			Dimension:   domain.DimensionFinancialHealth,
			Priority:    2,
			Enabled:     true,
		},
		{
			ID:          "brl_security_posture",
			OrgID:       org.ID,
			Title:       "Zero-Trust & Audit Recency",
			Instruction: "Require independent third-party security attestations (SOC2 Type II or ISO 27001) within the trailing 12 months.",
			Dimension:   domain.DimensionComplianceSecurity,
			Priority:    3,
			Enabled:     true,
		},
	}
	for _, br := range baseRules {
		_ = store.UpsertBaseRule(ctx, br)
	}

	// Sectors
	finSector := &domain.Sector{
		ID:          "sec_fintech",
		OrgID:       org.ID,
		Name:        "FinTech & Core Banking",
		Slug:        "fintech-core-banking",
		Description: "Regulated financial ledger, payments, and treasury infrastructure vendors.",
		Parameters: domain.SectorParameters{
			RequiredComplianceLevel: "SOC2 Type II + ISO 27001 + PCI-DSS Level 1",
			AllowedCertifications:   []string{"SOC2 Type II", "ISO 27001", "PCI-DSS", "DORA Ready"},
			MaxDebtToEquity:         1.20,
			MinRunwayMonths:         24,
			MinMarketPresenceYears:  4,
			RequiredBackingTier:     "Series B+ Institutional or Profitable Commercial",
		},
		Rules: []domain.SectorRule{
			{
				ID:            "srl_fin_1",
				Dimension:     domain.DimensionComplianceSecurity,
				Title:         "PCI-DSS & DORA Operational Resilience",
				Instruction:   "Vendors touching payment rails must hold active PCI-DSS or SOC2 Type II + ISO 27001 coverage.",
				Weight:        10,
				IsDealbreaker: true,
			},
			{
				ID:          "srl_fin_2",
				Dimension:   domain.DimensionFinancialHealth,
				Title:       "Conservative Balance-Sheet Leverage",
				Instruction: "Penalize vendors with Debt/Equity > 1.2x unless offset by >30 months of verified cash runway.",
				Weight:      8,
			},
			{
				ID:          "srl_fin_3",
				Dimension:   domain.DimensionMarketBacking,
				Title:       "Tier-1 Banking Ecosystem Connectivity",
				Instruction: "Prefer vendors backed by regulated financial institutions or with live core-banking integrations.",
				Weight:      7,
			},
		},
	}
	healthSector := &domain.Sector{
		ID:          "sec_healthtech",
		OrgID:       org.ID,
		Name:        "Healthcare & Clinical Cloud",
		Slug:        "healthcare-clinical-cloud",
		Description: "HIPAA/HITRUST clinical data and hospital workflow platforms.",
		Parameters: domain.SectorParameters{
			RequiredComplianceLevel: "HIPAA BAA + HITRUST r2 + SOC2 Type II",
			AllowedCertifications:   []string{"HIPAA", "HITRUST", "SOC2 Type II", "ISO 27701"},
			MaxDebtToEquity:         1.40,
			MinRunwayMonths:         18,
			MinMarketPresenceYears:  3,
			RequiredBackingTier:     "Series A+ Healthcare Specialist VC or Profitable",
		},
		Rules: []domain.SectorRule{
			{
				ID:            "srl_hlt_1",
				Dimension:     domain.DimensionComplianceSecurity,
				Title:         "Mandatory HIPAA BAA & PHI Encryption",
				Instruction:   "Vendor must execute a standard HIPAA BAA and attest HITRUST or SOC2 Type II controls.",
				Weight:        10,
				IsDealbreaker: true,
			},
		},
	}
	_ = store.UpsertSector(ctx, finSector)
	_ = store.UpsertSector(ctx, healthSector)
	ensureVastSectors(ctx, store, org.ID)

	bp := domain.DefaultTeamBlueprint(org.ID)
	_ = store.SaveTeamBlueprint(ctx, &bp)

	// Clients (Northstar assigned to FinTech Deal Desk -> visible to Marcus Chen; BioGenix unassigned to Marcus -> demonstrates RBAC client scoping!)
	northstar := &domain.Client{
		ID:                  "cli_northstar",
		OrgID:               org.ID,
		Name:                "Northstar Digital Bank",
		Industry:            "Commercial & Retail Banking",
		Website:             "https://northstarbank.example.com",
		PrimaryContactName:  "Hannah Lindqvist (VP Vendor Governance)",
		PrimaryContactEmail: "h.lindqvist@northstarbank.example.com",
		Notes:               "Tier-1 European digital bank expanding real-time settlement & multi-currency treasury rails.",
		AssignedTeamIDs:     []string{finTeam.ID},
		AssignedUserIDs:     []string{mgr.ID},
	}
	biogenix := &domain.Client{
		ID:                  "cli_biogenix",
		OrgID:               org.ID,
		Name:                "BioGenix Health Systems",
		Industry:            "Hospital Network & Diagnostics",
		Website:             "https://biogenix.example.com",
		PrimaryContactName:  "Dr. Samuel Park (CIO)",
		PrimaryContactEmail: "spark@biogenix.example.com",
		Notes:               "Regional hospital network modernizing clinical analytics procurement.",
		AssignedTeamIDs:     []string{healthTeam.ID},
		AssignedUserIDs:     []string{},
	}
	_ = store.CreateClient(ctx, northstar)
	_ = store.CreateClient(ctx, biogenix)

	ctrNorthstar := &domain.ContractPlan{
		ID:                            "ctr_northstar_2026",
		OrgID:                         org.ID,
		ClientID:                      northstar.ID,
		PlanName:                      "Enterprise Sourcing & Full Procurement Execution",
		Tier:                          domain.ContractTierEnterpriseExecution,
		Status:                        "ACTIVE",
		AnnualValueUSD:                185000,
		MaxProcurements:               12,
		MaxEvaluationsPerProcurement:  25,
		IncludesProcurementAssistance: true,
		StartDate:                     "2026-01-01T09:00:00Z",
		EndDate:                       "2027-01-01T17:00:00Z",
		ScopeNotes:                    "Includes AI vendor evaluation teams, due-diligence workshops, commercial negotiation support, and final contracting assistance.",
	}
	_ = store.CreateContract(ctx, ctrNorthstar)

	ctrBiogenix := &domain.ContractPlan{
		ID:                            "ctr_biogenix_2026",
		OrgID:                         org.ID,
		ClientID:                      biogenix.ID,
		PlanName:                      "Clinical Cloud Sourcing & Shortlist Plan",
		Tier:                          domain.ContractTierGrowth,
		Status:                        domain.ContractStatusActive,
		AnnualValueUSD:                95000,
		MaxProcurements:               6,
		MaxEvaluationsPerProcurement:  15,
		IncludesProcurementAssistance: false,
		StartDate:                     "2026-06-01T09:00:00Z",
		EndDate:                       "2027-06-01T17:00:00Z",
		ScopeNotes:                    "Covers HIPAA vendor AI evaluation runs and clinical compliance shortlisting.",
	}
	_ = store.CreateContract(ctx, ctrBiogenix)

	// Active Procurement for Northstar
	proc := &domain.Procurement{
		ID:                   "prc_northstar_ledger",
		OrgID:                org.ID,
		ClientID:             northstar.ID,
		ContractID:           ctrNorthstar.ID,
		Title:                "Core Real-Time Payment Ledger & Settlement Engine",
		Code:                 "PRC-2026-NS01",
		Status:               domain.ProcurementShortlisting,
		DefaultSectorID:      finSector.ID,
		BudgetRangeUSD:       "$1.2M - $2.0M ARR",
		TargetCompletionDate: "2027-03-31",
		ClientExpectations:   "Northstar requires a cloud-native double-entry payment ledger handling 15,000 TPS with zero data loss, EU data residency (Frankfurt/Dublin), active SOC2 Type II + PCI-DSS, low vendor debt profile, and direct SEPA Instant + SWIFT ISO 20022 connectivity.",
		CreatedBy:            admin.ID,
		Rules: []domain.ProcurementRule{
			{
				ID:          "prl_ns_1",
				Dimension:   domain.DimensionComplianceSecurity,
				Title:       "EU Sovereign Cloud Deployment",
				Instruction: "Must support dedicated VPC deployment in EU-Central with customer-managed KMS keys.",
				Priority:    "DEALBREAKER",
			},
			{
				ID:          "prl_ns_2",
				Dimension:   domain.DimensionMarketBacking,
				Title:       "Live ISO 20022 & SEPA Instant References",
				Instruction: "Vendor must demonstrate at least 2 live regulated European banking customers.",
				Priority:    "MUST_HAVE",
			},
		},
	}
	_ = store.CreateProcurement(ctx, proc)

	// 3 Candidate Companies across stages
	dte1, dte2, dte3 := 0.42, 0.95, 1.85
	rw1, rw2, rw3 := 36, 26, 11
	yr1, yr2, yr3 := 7, 5, 2
	score1 := 91

	comp1 := &domain.CandidateCompany{
		ID:                       "cmp_vaultcore",
		OrgID:                    org.ID,
		ProcurementID:            proc.ID,
		SectorID:                 finSector.ID,
		Name:                     "VaultCore Ledger Systems",
		Website:                  "https://vaultcore.example.io",
		Country:                  "Germany",
		HeadcountRange:           "250-500",
		EstimatedDebtToEquity:    &dte1,
		EstimatedRunwayMonths:    &rw1,
		YearsInMarket:            &yr1,
		ComplianceCertifications: []string{"SOC2 Type II", "ISO 27001", "PCI-DSS", "DORA Ready"},
		BackingSummary:           "Series C ($110M) led by Frankfurt FinTech Ventures & Deutsche Clearing Partners; cash-flow positive.",
		MarketConnectionNotes:    "Powers 6 European challenger banks; certified SEPA Instant & SWIFT CBPR+ gateway.",
		AdditionalContext:        "Completed technical architecture walkthrough with zero critical findings.",
		Stage:               domain.StageShortlisted,
		EligibleForNextStep: true,
		LatestScore:         &score1,
		LatestVerdict:       "RECOMMENDED",
		LatestOutput: &domain.StandardizedEvaluationOutput{
			TotalScore: score1,
			Stats: []domain.StandardizedStatItem{
				{Label: "Debt/Equity", Stat: "0.42x"},
				{Label: "Runway", Stat: "36mo"},
				{Label: "Throughput", Stat: "15k+ TPS"},
			},
			Labels:   []string{"SOC2 Type II", "ISO 27001", "PCI-DSS", "DORA Ready"},
			Synopsis: "Cash-flow positive Frankfurt payment ledger meeting all EU sovereign KMS, PCI-DSS Level 1, and SEPA Instant requirements.",
		},
	}
	comp2 := &domain.CandidateCompany{
		ID:                       "cmp_paystream",
		OrgID:                    org.ID,
		ProcurementID:            proc.ID,
		SectorID:                 finSector.ID,
		Name:                     "PayStream Clearing Mesh",
		Website:                  "https://paystream.example.io",
		Country:                  "Netherlands",
		HeadcountRange:           "120-250",
		EstimatedDebtToEquity:    &dte2,
		EstimatedRunwayMonths:    &rw2,
		YearsInMarket:            &yr2,
		ComplianceCertifications: []string{"SOC2 Type II", "ISO 27001", "PCI-DSS"},
		BackingSummary:           "Series B ($58M) backed by Amsterdam Institutional Capital & Nordic Pay Group.",
		MarketConnectionNotes:    "Strong Benelux & Nordic payment hub integrations; 3 Tier-2 EU bank deployments.",
		AdditionalContext:        "Eligible for parallel commercial due-diligence track alongside VaultCore.",
		Stage:                    domain.StageIdentified,
		EligibleForNextStep:      false,
	}
	comp3 := &domain.CandidateCompany{
		ID:                       "cmp_clearledger",
		OrgID:                    org.ID,
		ProcurementID:            proc.ID,
		SectorID:                 finSector.ID,
		Name:                     "ClearLedger Nova",
		Website:                  "https://clearledger.example.io",
		Country:                  "United Kingdom",
		HeadcountRange:           "30-60",
		EstimatedDebtToEquity:    &dte3,
		EstimatedRunwayMonths:    &rw3,
		YearsInMarket:            &yr3,
		ComplianceCertifications: []string{"SOC2 Type II"},
		BackingSummary:           "Seed+ Venture Debt ($14M); seeking Series A bridge.",
		MarketConnectionNotes:    "Modern Rust ledger engine, but only EMI fintech pilots and no PCI-DSS Level 1 attestation yet.",
		Stage:                    domain.StageIdentified,
	}
	_ = store.CreateCandidateCompany(ctx, comp1)
	_ = store.CreateCandidateCompany(ctx, comp2)
	_ = store.CreateCandidateCompany(ctx, comp3)

	// Seed Procurement Brief file + VaultCore Evaluation Summary file
	briefContent := []byte("# Northstar Digital Bank — Core Payment Ledger RFP Brief (PRC-2026-NS01)\n\n" +
		"## Scope & Technical Mandate\n" +
		"- **Throughput:** 15,000 TPS sustained double-entry postings\n" +
		"- **Compliance:** SOC2 Type II, ISO 27001, PCI-DSS Level 1, EU DORA alignment\n" +
		"- **Residency:** EU-Central sovereign deployment (Frankfurt / Dublin)\n" +
		"- **Advisory Scope:** AI Multi-Agent Vendor Screening + Parallel Shortlist Negotiation\n")
	briefKey := org.ID + "/" + proc.ID + "/fil_demo_brief_RFP-Brief.md"
	briefSize, _ := storage.Save(ctx, briefKey, bytes.NewReader(briefContent))
	briefFile := &domain.ProcurementFile{
		ID:            "fil_demo_brief",
		OrgID:         org.ID,
		ProcurementID: proc.ID,
		FileName:      "Northstar-Core-Ledger-RFP-Brief.md",
		MimeType:      "text/markdown",
		SizeBytes:     briefSize,
		StorageKey:    briefKey,
		Category:      "BRIEF",
		UploadedBy:    admin.Name,
	}
	_ = store.CreateFileRecord(ctx, briefFile)

	// Queue PayStream & ClearLedger evaluations as PENDING so the worker pod automatically picks them up!
	for _, cmp := range []*domain.CandidateCompany{comp1, comp2, comp3} {
		ev := &domain.EvaluationRun{
			OrgID:         org.ID,
			ProcurementID: proc.ID,
			CompanyID:     cmp.ID,
			CompanyName:   cmp.Name,
			Status:        domain.EvalStatusPending,
			CreatedBy:     admin.ID,
		}
		_ = store.CreateEvaluationRun(ctx, ev)
	}

	// Seed Collaboration Note & Scheduled Meeting
	_ = store.CreateCompanyNote(ctx, &domain.CompanyNote{
		ID:                "not_demo_1",
		OrgID:             org.ID,
		ProcurementID:     proc.ID,
		CompanyID:         comp1.ID,
		AuthorID:          mgr.ID,
		AuthorName:        mgr.Name,
		Content:           "Completed security & DORA resilience review with VaultCore CISO. Attached RFP brief verification notes. Ready to advance alongside PayStream once AI evaluation dossier finalizes.",
		StageAtNote:       domain.StageShortlisted,
		AttachmentFileIDs: []string{briefFile.ID},
	})

	start := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Hour)
	_ = store.CreateMeeting(ctx, &domain.ScheduledMeeting{
		ID:            "mtg_demo_1",
		OrgID:         org.ID,
		ProcurementID: proc.ID,
		CompanyID:     comp1.ID,
		Title:         "VaultCore Commercial SLA & Escrow Negotiation",
		Agenda:        "Review multi-year volume pricing tiers, Frankfurt failover RTO/RPO guarantees, and source-code escrow clauses with Northstar VP Vendor Governance.",
		MeetingLink:   "https://meet.apex.io/northstar-vaultcore-sla",
		Location:      "Virtual / Frankfurt Hybrid",
		StartTime:     start,
		EndTime:       start.Add(60 * time.Minute),
		Attendees:     []string{"m.chen@apex.io", "h.lindqvist@northstarbank.example.com", "deals@vaultcore.example.io"},
		Status:        "SCHEDULED",
		CreatedBy:     mgr.ID,
	})

	// Seed Password-Protected Client Share Link (token: "demo-northstar-2026", password: "northstar")
	sharePw, _ := hasher.Hash("northstar")
	exp := time.Now().UTC().Add(30 * 24 * time.Hour)
	_ = store.CreateShareLink(ctx, &domain.ShareLink{
		ID:                   "shr_demo_northstar",
		OrgID:                org.ID,
		ProcurementID:        proc.ID,
		Token:                "demo-northstar-2026",
		Label:                "Northstar Executive Committee Data Room",
		PasswordHash:         sharePw,
		ExpiresAt:            &exp,
		AllowDownload:        true,
		IncludeCompanyScores: true,
		ExposedFileIDs:       []string{}, // Empty = automatically exposes BRIEF & generated EVALUATION_DOSSIER files!
		CreatedBy:            mgr.ID,
	})

	log.Printf("seeded demo organization %q (admin@apex.io / admin123, manager@apex.io / manager123, share token: demo-northstar-2026 / pw: northstar)", org.Name)
	ensureComposableTemplatesForApex(ctx, store, storage)
	return nil
}

func ensureComposableTemplatesForApex(ctx context.Context, store ports.DatastorePort, storage ports.FileStoragePort) {
	const orgID = "org_apex_partners"
	if _, err := store.OrganizationByID(ctx, orgID); err != nil {
		return
	}
	// Ensure default Agent Templates & Team Templates exist (including Jev Probability Gatekeeper & Hybrid Team)
	existingAgents, _ := store.ListAgentTemplates(ctx, orgID)
	hasJevGate := false
	for _, a := range existingAgents {
		if a.ID == "agt_jev_gate_"+orgID || a.Archetype == domain.ArchetypeDecisionGate {
			hasJevGate = true
			break
		}
	}
	if !hasJevGate {
		for _, def := range domain.DefaultAgentTemplates(orgID) {
			if def.Archetype == domain.ArchetypeDecisionGate {
				cp := def
				_ = store.UpsertAgentTemplate(ctx, &cp)
			}
		}
	}
	existingTeams, _ := store.ListTeamTemplates(ctx, orgID)
	hasJevTeam := false
	for _, tt := range existingTeams {
		if tt.ID == "tt_jev_hybrid_"+orgID {
			hasJevTeam = true
			break
		}
	}
	if !hasJevTeam {
		for _, def := range domain.DefaultTeamTemplates(orgID) {
			if def.ID == "tt_jev_hybrid_"+orgID {
				cp := def
				_ = store.UpsertTeamTemplate(ctx, &cp)
			}
		}
	}

	// Seed Reusable Rule Groups (with Group & Rule Conditions) once
	if groups, err := store.ListRuleGroups(ctx, orgID); err == nil && len(groups) == 0 {
		_ = store.UpsertRuleGroup(ctx, &domain.RuleGroup{
			ID:           "rgrp_cross_border_gdpr",
			OrgID:        orgID,
			Name:         "Cross-Border GDPR & Data Sovereignty Pack",
			Description:  "Reusable regulatory group activated when candidate vendor operates outside primary jurisdiction or handles EU regulated workloads.",
			LayerScope:   "REUSABLE",
			DefaultTopic: domain.DimensionComplianceSecurity,
			Enabled:      true,
			Conditions: []domain.ConditionClause{
				{Field: "company.country", Operator: "NOT_IN", Values: []string{"SANCTIONED"}},
			},
			Rules: []domain.RuleStatement{
				{
					ID:          "rst_gdpr_1",
					Title:       "EU/EEA Data Residency & Sub-Processor Registry",
					Instruction: "Vendor must publish a sub-processor registry and support regional data pinning in EU-Central or UK.",
					Dimension:   domain.DimensionComplianceSecurity,
					Severity:    "MUST_HAVE",
					Weight:      9,
					Enabled:     true,
				},
				{
					ID:          "rst_gdpr_2",
					Title:       "Enterprise BYOK / Customer-Managed KMS Keys",
					Instruction: "For Enterprise Execution contracts, require customer-managed encryption keys (BYOK/HYOK) with instant revocation.",
					Dimension:   domain.DimensionComplianceSecurity,
					Severity:    "MUST_HAVE",
					Weight:      8,
					Enabled:     true,
					Conditions: []domain.ConditionClause{
						{Field: "contractTier", Operator: "IN", Values: []string{"ENTERPRISE_EXECUTION"}},
					},
				},
			},
		})
		_ = store.UpsertRuleGroup(ctx, &domain.RuleGroup{
			ID:           "rgrp_runway_covenants",
			OrgID:        orgID,
			Name:         "Early-Stage Runway & Escrow Protection Pack",
			Description:  "Automatically triggers enhanced liquidity & source-code escrow scrutiny when vendor runway is under 24 months.",
			LayerScope:   "ORG_BASE",
			DefaultTopic: domain.DimensionFinancialHealth,
			Enabled:      true,
			Conditions: []domain.ConditionClause{
				{Field: "company.estimatedRunwayMonths", Operator: "LT", Values: []string{"24"}},
			},
			Rules: []domain.RuleStatement{
				{
					ID:          "rst_runway_1",
					Title:       "Source-Code Escrow & Step-In Continuity Clause",
					Instruction: "Require tri-party source-code & container escrow and 12-month transition support covenant when cash runway is < 24 months.",
					Dimension:   domain.DimensionFinancialHealth,
					Severity:    "MUST_HAVE",
					Weight:      9,
					Enabled:     true,
				},
			},
		})
	}

	// Seed Layer-1 Org Base Audit Concerns once
	if concerns, err := store.ListOrgAuditConcerns(ctx, orgID); err == nil && len(concerns) == 0 {
		_ = store.UpsertOrgAuditConcern(ctx, &domain.AuditConcern{
			ID:       "oac_self_attest",
			OrgID:    orgID,
			Layer:    "ORG_BASE",
			Title:    "Challenge Unverified Self-Attestations",
			Concern:  "Do not accept marketing claims of compliance without named third-party audit standards (SOC2 Type II, ISO 27001, PCI-DSS, HITRUST).",
			Severity: "CRITICAL",
			Enabled:  true,
		})
		_ = store.UpsertOrgAuditConcern(ctx, &domain.AuditConcern{
			ID:       "oac_cross_consistency",
			OrgID:    orgID,
			Layer:    "ORG_BASE",
			Title:    "Cross-Domain Burn vs. Enterprise SLA Consistency",
			Concern:  "Check whether thin cash runway or small headcount contradicts promised 24/7 global mission-critical SLA commitments.",
			Severity: "HIGH",
			Enabled:  true,
		})
	}

	// Enrich FinTech Sector with Default Team + Conditional Deep-Debate Team + Sector Audit Concern
	if finSec, err := store.SectorByID(ctx, orgID, "sec_fintech"); err == nil && finSec != nil && finSec.DefaultTeamTemplateID == "" {
		finSec.DefaultTeamTemplateID = "tt_standard_audit_" + orgID
		finSec.AttachedRuleGroupIDs = []string{"rgrp_cross_border_gdpr"}
		finSec.TeamBindings = []domain.SectorTeamBinding{
			{
				ID:             "stb_fin_enterprise",
				Label:          "Enterprise Execution Deep-Debate Upgrade",
				TeamTemplateID: "tt_regulated_debate_" + orgID,
				Priority:       1,
				Conditions: []domain.ConditionClause{
					{Field: "contractTier", Operator: "IN", Values: []string{"ENTERPRISE_EXECUTION"}},
				},
			},
		}
		finSec.AuditConcerns = []domain.AuditConcern{
			{
				ID:       "sac_fin_baas",
				Layer:    "SECTOR",
				Title:    "Fourth-Party Sponsor Bank & Settlement Chain Risk",
				Concern:  "Probe whether core ledger/payment settlement relies on fragile fourth-party BaaS intermediaries or single-region cloud dependencies.",
				Severity: "CRITICAL",
				Enabled:  true,
			},
		}
		_ = store.UpsertSector(ctx, finSec)
	}

	// Enrich Northstar Client (Layer 3) with Standing Client Rule & Standing Audit Concern
	if ns, err := store.ClientByID(ctx, orgID, "cli_northstar"); err == nil && ns != nil && len(ns.Rules) == 0 && len(ns.AuditConcerns) == 0 {
		ns.Rules = []domain.ClientRule{
			{
				ID:          "crl_ns_residency",
				Dimension:   domain.DimensionComplianceSecurity,
				Severity:    "MUST_HAVE",
				Title:       "Northstar Standing Mandate: EU/EEA Sovereign Failover",
				Instruction: "All production ledger & PII workloads for Northstar Digital Bank must support active-active failover within EU/EEA jurisdictions.",
			},
		}
		ns.AuditConcerns = []domain.AuditConcern{
			{
				ID:       "cac_ns_lockin",
				Layer:    "CLIENT",
				Title:    "Zero Proprietary Ledger Format Lock-In",
				Concern:  "Ensure vendor provides documented open export schemas and migration APIs so Northstar is never locked into proprietary settlement formats.",
				Severity: "HIGH",
				Enabled:  true,
			},
		}
		_ = store.UpdateClient(ctx, ns)
	}

	// Ensure VaultCore demo company showcases StandardizedOutput + stored PDF Evaluation Report for instant preview/download
	if vc, err := store.CandidateCompanyByID(ctx, orgID, "cmp_vaultcore"); err == nil && vc != nil {
		if vc.LatestOutput == nil {
			sc := 91
			if vc.LatestScore != nil {
				sc = *vc.LatestScore
			}
			vc.LatestOutput = &domain.StandardizedEvaluationOutput{
				TotalScore: sc,
				Stats: []domain.StandardizedStatItem{
					{Label: "Debt/Equity", Stat: "0.42x"},
					{Label: "Runway", Stat: "36mo"},
					{Label: "Throughput", Stat: "15k+ TPS"},
				},
				Labels:   []string{"SOC2 Type II", "ISO 27001", "PCI-DSS", "DORA Ready"},
				Synopsis: "Cash-flow positive Frankfurt payment ledger meeting all EU sovereign KMS, PCI-DSS Level 1, and SEPA Instant requirements.",
			}
			_ = store.UpdateCandidateCompany(ctx, vc)
		}
		if storage != nil {
			if _, fErr := store.FileRecordByID(ctx, orgID, "fil_demo_vaultcore_pdf"); fErr != nil {
				proc, _ := store.ProcurementByID(ctx, orgID, vc.ProcurementID)
				sc := 91
				pdfBytes := sharedsvc.BuildEvaluationReportPDF(sharedsvc.EvaluationReportPDFInput{
					OrgName:              "Apex Procurement Advisory",
					WorkerID:             "worker-pod-seed",
					GeneratedAt:          time.Now().UTC(),
					Procurement:          proc,
					Company:              vc,
					DebateRoundsExecuted: 2,
					OverallScore:         sc,
					Verdict:              "RECOMMENDED",
					Eligible:             true,
					ExecutiveSummary:     "VaultCore Ledger Systems achieved 91/100 (RECOMMENDED) across Security/Compliance, Financial Health, Market Backing, and Red-Team Audit review.",
					StandardizedOutput:   *vc.LatestOutput,
					RiskFlags:            []string{"Confirm multi-year Frankfurt failover SLA penalties during final contract redlines"},
					SynthesizerRun: domain.EvaluationAgentRun{
						SlotKey:          "lead_synthesizer",
						AgentTitle:       "Lead Procurement Coordinator",
						Archetype:        domain.ArchetypeCoordinator,
						IsSynthesizer:    true,
						ModelUsed:        "builtin-structured-evaluator",
						Score:            &sc,
						Verdict:          "RECOMMENDED",
						FindingsMarkdown: "## Executive Procurement Assessment - VaultCore Ledger Systems\n- Verified active SOC2 Type II, ISO 27001, PCI-DSS Level 1, and DORA operational resilience.\n- Confirmed 36-month cash runway and conservative 0.42x debt-to-equity balance sheet.\n- Live SEPA Instant & SWIFT ISO 20022 production references across 6 European banks.",
					},
				})
				pdfKey := orgID + "/" + vc.ProcurementID + "/fil_demo_vaultcore_pdf_AI-Evaluation-Report-vaultcore.pdf"
				if sz, sErr := storage.Save(ctx, pdfKey, bytes.NewReader(pdfBytes)); sErr == nil {
					_ = store.CreateFileRecord(ctx, &domain.ProcurementFile{
						ID:            "fil_demo_vaultcore_pdf",
						OrgID:         orgID,
						ProcurementID: vc.ProcurementID,
						CompanyID:     vc.ID,
						FileName:      "AI-Evaluation-Report-vaultcore-ledger-systems.pdf",
						MimeType:      "application/pdf",
						SizeBytes:     sz,
						StorageKey:    pdfKey,
						Category:      "EVALUATION_DOSSIER",
						UploadedBy:    "AI Evaluation Team (worker-pod-seed)",
					})
				}
			}
		}
	}

	ensureDefaultModelsForApex(ctx, store, orgID)
	ensureVastSectors(ctx, store, orgID)
}

func ensureDefaultModelsForApex(ctx context.Context, store ports.DatastorePort, orgID string) {
	existing, _ := store.ListModels(ctx, orgID)
	hasModel := func(provider, modelID string) bool {
		for _, m := range existing {
			if m.Provider == provider && m.ModelID == modelID {
				return true
			}
		}
		return false
	}

	grokKey := os.Getenv("XAI_API_KEY")
	if grokKey == "" {
		grokKey = os.Getenv("GROK_API_KEY")
	}

	candidates := []*domain.ModelConfig{
		{
			ID:              "mdl_gemini_flash_" + orgID,
			OrgID:           orgID,
			Name:            "gemini-2.5-flash",
			Provider:        "gemini",
			ModelID:         "gemini-2.5-flash",
			BaseURL:         "https://generativelanguage.googleapis.com/v1beta/openai",
			APIKey:          os.Getenv("GEMINI_API_KEY"),
			ReasoningEffort: "medium",
			CostTier:        "fast_economy",
			Enabled:         true,
			SortOrder:       10,
		},
		{
			ID:              "mdl_grok_2_" + orgID,
			OrgID:           orgID,
			Name:            "grok-2-latest",
			Provider:        "grok",
			ModelID:         "grok-2-latest",
			BaseURL:         "https://api.x.ai/v1",
			APIKey:          grokKey,
			ReasoningEffort: "medium",
			CostTier:        "balanced",
			Enabled:         true,
			SortOrder:       20,
		},
		{
			ID:              "mdl_gemini_cli_" + orgID,
			OrgID:           orgID,
			Name:            "gemini-cli",
			Provider:        "gemini-cli",
			ModelID:         "gemini-2.5-flash",
			ReasoningEffort: "medium",
			CostTier:        "fast_economy",
			Enabled:         true,
			SortOrder:       30,
		},
		{
			ID:              "mdl_grok_cli_" + orgID,
			OrgID:           orgID,
			Name:            "grok-cli",
			Provider:        "grok-cli",
			ModelID:         "grok-2-latest",
			ReasoningEffort: "medium",
			CostTier:        "balanced",
			Enabled:         true,
			SortOrder:       40,
		},
		{
			ID:              "mdl_copilot_cli_" + orgID,
			OrgID:           orgID,
			Name:            "copilot-cli",
			Provider:        "copilot-cli",
			ModelID:         "auto",
			ReasoningEffort: "medium",
			CostTier:        "balanced",
			Enabled:         true,
			SortOrder:       50,
		},
	}

	for _, m := range candidates {
		if !hasModel(m.Provider, m.ModelID) {
			_ = store.UpsertModel(ctx, m)
		}
	}

	_ = store.UpsertSlotModelDefault(ctx, domain.SlotModelDefault{
		OrgID:   orgID,
		SlotKey: "default",
		ModelID: "mdl_gemini_cli_" + orgID,
	})
}

func ensureVastSectors(ctx context.Context, store ports.DatastorePort, orgID string) {
	existing, _ := store.ListSectors(ctx, orgID)
	hasSlug := func(slug string) bool {
		for _, s := range existing {
			if s.Slug == slug {
				return true
			}
		}
		return false
	}

	taxonomy := []*domain.Sector{
		{
			ID:          "sec_fintech_banking_" + orgID,
			OrgID:       orgID,
			Name:        "FinTech & Core Banking Systems",
			Slug:        "fintech-banking",
			Description: "Transactional ledgers, core banking platforms, and financial infrastructure.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC2 Type II + ISO 27001 + PCI-DSS",
				AllowedCertifications:   []string{"SOC2 Type II", "ISO 27001", "PCI-DSS Level 1", "BAFIN Attestation"},
				MaxDebtToEquity:         1.20,
				MinRunwayMonths:         18,
				MinMarketPresenceYears:  4,
				RequiredBackingTier:     "Tier-1 Financial VC or Profitable",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_fb_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "Mandatory Annual SOC2 Type II & Penetration Audit",
					Instruction:   "Vendor must present an unqualified SOC2 Type II report completed within the last 12 months.",
					Weight:        10,
					IsDealbreaker: true,
				},
				{
					ID:          "srl_fb_2",
					Dimension:   domain.DimensionFinancialHealth,
					Title:       "Conservative Leverage Cap",
					Instruction: "Penalize vendors with Debt/Equity > 1.2x unless offset by >24 months of verified cash runway.",
					Weight:      8,
				},
			},
		},
		{
			ID:          "sec_payments_settlement_" + orgID,
			OrgID:       orgID,
			Name:        "Payments & Real-Time Settlement Rails",
			Slug:        "payments-settlement",
			Description: "Payment gateways, card issuing, ISO 20022 messaging, and real-time settlement networks.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "PCI-DSS Level 1 + SOC2 Type II",
				AllowedCertifications:   []string{"PCI-DSS Level 1", "SOC2 Type II", "ISO 27001", "SWIFT CSP"},
				MaxDebtToEquity:         1.00,
				MinRunwayMonths:         24,
				MinMarketPresenceYears:  4,
				RequiredBackingTier:     "Regulated Financial Entity or Tier-1 Backing",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_ps_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "Mandatory PCI-DSS Level 1 Attestation",
					Instruction:   "Payment processor must demonstrate active PCI-DSS Level 1 compliance with zero critical findings.",
					Weight:        10,
					IsDealbreaker: true,
				},
			},
		},
		{
			ID:          "sec_cybersecurity_identity_" + orgID,
			OrgID:       orgID,
			Name:        "Cybersecurity, Zero-Trust & Identity Governance",
			Slug:        "cybersecurity-identity",
			Description: "Zero-trust network access, EDR, SIEM, identity & access management (IAM), and cryptographic keys.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC2 Type II + ISO 27001 + FedRAMP",
				AllowedCertifications:   []string{"SOC2 Type II", "ISO 27001", "FedRAMP Moderate", "FIPS 140-3"},
				MaxDebtToEquity:         1.50,
				MinRunwayMonths:         18,
				MinMarketPresenceYears:  3,
				RequiredBackingTier:     "Top-tier Security Syndicate or Public",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_cs_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "Zero-Trust Architecture & Hardware Key Attestation",
					Instruction:   "All privileged admin access must enforce FIDO2/WebAuthn hardware tokens and audit logging.",
					Weight:        9,
					IsDealbreaker: true,
				},
			},
		},
		{
			ID:          "sec_cloud_devops_" + orgID,
			OrgID:       orgID,
			Name:        "Cloud Infrastructure, Observability & Site Reliability",
			Slug:        "cloud-devops",
			Description: "Multi-cloud hosting, APM monitoring, Kubernetes orchestration, and logging telemetry.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC2 Type II + ISO 27001",
				AllowedCertifications:   []string{"SOC2 Type II", "ISO 27001", "CSA STAR"},
				MaxDebtToEquity:         1.40,
				MinRunwayMonths:         18,
				MinMarketPresenceYears:  3,
				RequiredBackingTier:     "Institutional Infrastructure Fund",
			},
			Rules: []domain.SectorRule{
				{
					ID:          "srl_cd_1",
					Dimension:   domain.DimensionComplianceSecurity,
					Title:       "Multi-Availability Zone Active-Active Redundancy",
					Instruction: "Vendor must guarantee multi-AZ redundancy with 99.99% contractual uptime SLA.",
					Weight:      9,
				},
			},
		},
		{
			ID:          "sec_enterprise_ai_ml_" + orgID,
			OrgID:       orgID,
			Name:        "Enterprise AI, LLM Infrastructure & Data Intelligence",
			Slug:        "enterprise-ai-ml",
			Description: "Foundation model gateways, vector databases, ML fine-tuning, and automated cognitive agents.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC2 Type II + ISO 42001 (AI Management)",
				AllowedCertifications:   []string{"SOC2 Type II", "ISO 42001", "EU AI Act Attestation"},
				MaxDebtToEquity:         1.60,
				MinRunwayMonths:         20,
				MinMarketPresenceYears:  2,
				RequiredBackingTier:     "Tier-1 AI Venture Syndicate",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_ai_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "Customer Data Isolation & Zero Model Training Clause",
					Instruction:   "Vendor must contractually certify that enterprise prompt data is never retained or used for model training.",
					Weight:        10,
					IsDealbreaker: true,
				},
			},
		},
		{
			ID:          "sec_healthcare_clinical_" + orgID,
			OrgID:       orgID,
			Name:        "Healthcare Technology, Clinical Cloud & HealthTech",
			Slug:        "healthcare-clinical",
			Description: "Electronic health records, clinical telemetry, hospital workflow platforms, and PHI repositories.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "HIPAA BAA + HITRUST r2 + SOC2 Type II",
				AllowedCertifications:   []string{"HIPAA", "HITRUST", "SOC2 Type II", "ISO 27701"},
				MaxDebtToEquity:         1.30,
				MinRunwayMonths:         18,
				MinMarketPresenceYears:  3,
				RequiredBackingTier:     "HealthTech Specialist VC or Public",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_hc_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "Mandatory HIPAA Business Associate Agreement",
					Instruction:   "Vendor must execute a standard HIPAA BAA with encrypted at-rest and in-transit PHI controls.",
					Weight:        10,
					IsDealbreaker: true,
				},
			},
		},
		{
			ID:          "sec_supply_chain_logistics_" + orgID,
			OrgID:       orgID,
			Name:        "Supply Chain, Procurement & Global Logistics SaaS",
			Slug:        "supply-chain-logistics",
			Description: "Freight management, automated warehousing, vendor catalogs, and multi-tier supplier visibility.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "ISO 27001 + SOC2 Type II",
				AllowedCertifications:   []string{"ISO 27001", "SOC2 Type II", "TISAX", "GS1 EDI"},
				MaxDebtToEquity:         1.50,
				MinRunwayMonths:         18,
				MinMarketPresenceYears:  3,
				RequiredBackingTier:     "Supply Chain Growth Fund",
			},
			Rules: []domain.SectorRule{
				{
					ID:          "srl_sc_1",
					Dimension:   domain.DimensionComplianceSecurity,
					Title:       "Tier-1 Supplier EDI & Customs Interoperability",
					Instruction: "Vendor platform must support standard EDI / GS1 protocol integration with global customs brokers.",
					Weight:      8,
				},
			},
		},
		{
			ID:          "sec_enterprise_erp_operations_" + orgID,
			OrgID:       orgID,
			Name:        "Enterprise ERP, Billing & Core Business Operations",
			Slug:        "enterprise-erp-operations",
			Description: "General ledger, revenue recognition, contract lifecycle management, and corporate ERP systems.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC1 Type II + SOC2 Type II + SOX 404",
				AllowedCertifications:   []string{"SOC1 Type II", "SOC2 Type II", "ISO 27001"},
				MaxDebtToEquity:         1.20,
				MinRunwayMonths:         24,
				MinMarketPresenceYears:  5,
				RequiredBackingTier:     "Enterprise Software Public or PE Backed",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_erp_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "SOC1 Type II (SSAE 18 / ISAE 3402) Financial Control Attestation",
					Instruction:   "Vendor must provide SOC1 Type II report certifying internal financial reporting controls.",
					Weight:        10,
					IsDealbreaker: true,
				},
			},
		},
		{
			ID:          "sec_regtech_legaltech_" + orgID,
			OrgID:       orgID,
			Name:        "RegTech, LegalTech & Regulatory Compliance",
			Slug:        "regtech-legaltech",
			Description: "Sanctions screening, AML KYC verification, policy management, and contract analytics.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC2 Type II + ISO 27001 + GDPR",
				AllowedCertifications:   []string{"SOC2 Type II", "ISO 27001", "ISO 27701", "GDPR Attestation"},
				MaxDebtToEquity:         1.40,
				MinRunwayMonths:         18,
				MinMarketPresenceYears:  3,
				RequiredBackingTier:     "RegTech Syndicate or Profitable",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_rt_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "GDPR Data Sovereignty & EU/UK Data Isolation",
					Instruction:   "Vendor must support EU-only data residency and immutable audit trails for AML/KYC screening.",
					Weight:        10,
					IsDealbreaker: true,
				},
			},
		},
		{
			ID:          "sec_insurtech_risk_" + orgID,
			OrgID:       orgID,
			Name:        "InsurTech, Actuarial & Risk Underwriting",
			Slug:        "insurtech-risk",
			Description: "Claims automation, reinsurance calculation engines, actuarial modeling, and policy management.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC2 Type II + ISO 27001",
				AllowedCertifications:   []string{"SOC2 Type II", "ISO 27001", "Solvency II Attestation"},
				MaxDebtToEquity:         1.20,
				MinRunwayMonths:         24,
				MinMarketPresenceYears:  4,
				RequiredBackingTier:     "InsurTech Strategic Reinsurer or Tier-1 VC",
			},
			Rules: []domain.SectorRule{
				{
					ID:          "srl_ins_1",
					Dimension:   domain.DimensionComplianceSecurity,
					Title:       "Actuarial Model Governance & Explainability Audit",
					Instruction: "Risk pricing models must have documented validation reports and explainable risk factor weighting.",
					Weight:      9,
				},
			},
		},
		{
			ID:          "sec_defense_aerospace_" + orgID,
			OrgID:       orgID,
			Name:        "Defense, Aerospace & Public Sector GovCloud",
			Slug:        "defense-aerospace",
			Description: "Aviation telemetry, mission-critical defense systems, CMMC supply chain security, and GovCloud.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "FedRAMP High + ITAR + CMMC Level 2+",
				AllowedCertifications:   []string{"FedRAMP High", "ITAR Certified", "CMMC Level 2+", "SOC2 Type II"},
				MaxDebtToEquity:         1.00,
				MinRunwayMonths:         24,
				MinMarketPresenceYears:  5,
				RequiredBackingTier:     "Defense Prime Partner or Cleared Sovereign Backing",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_def_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "Mandatory ITAR & FedRAMP High Isolation",
					Instruction:   "All infrastructure and operational personnel must meet US Citizen ITAR compliance and FedRAMP High isolation.",
					Weight:        10,
					IsDealbreaker: true,
				},
			},
		},
		{
			ID:          "sec_cleantech_energy_" + orgID,
			OrgID:       orgID,
			Name:        "CleanTech, Utilities & Energy Grid Systems",
			Slug:        "cleantech-energy",
			Description: "Smart grid management, distributed energy resources, carbon accounting, and utility SCADA.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "NERC CIP + ISO 27001 + SOC2 Type II",
				AllowedCertifications:   []string{"NERC CIP", "ISO 27001", "SOC2 Type II", "GHG Protocol"},
				MaxDebtToEquity:         1.50,
				MinRunwayMonths:         24,
				MinMarketPresenceYears:  4,
				RequiredBackingTier:     "Energy Transition Capital or Utility Consortium",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_eng_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "NERC CIP Critical Infrastructure Protection",
					Instruction:   "Vendor interfacing with energy grid operations must attest full compliance with NERC CIP standards.",
					Weight:        10,
					IsDealbreaker: true,
				},
			},
		},
		{
			ID:          "sec_telecom_networking_" + orgID,
			OrgID:       orgID,
			Name:        "Telecommunications, 5G & Networking Hardware/SaaS",
			Slug:        "telecom-networking",
			Description: "Carrier network virtualization, optical transport, 5G packet core, and enterprise SD-WAN.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "NEBS Level 3 + ISO 27001 + SOC2 Type II",
				AllowedCertifications:   []string{"NEBS Level 3", "ISO 27001", "SOC2 Type II", "TL 9000"},
				MaxDebtToEquity:         1.30,
				MinRunwayMonths:         20,
				MinMarketPresenceYears:  4,
				RequiredBackingTier:     "Telecom Strategic Investor or Public",
			},
			Rules: []domain.SectorRule{
				{
					ID:          "srl_tel_1",
					Dimension:   domain.DimensionComplianceSecurity,
					Title:       "Sub-Millisecond Low Latency SLA Guarantee",
					Instruction: "Carrier routing layers must prove sub-millisecond core switching latency under simulated 100Gbps peak load.",
					Weight:      8,
				},
			},
		},
		{
			ID:          "sec_data_warehousing_" + orgID,
			OrgID:       orgID,
			Name:        "Data Engineering, Streaming & Analytics Warehousing",
			Slug:        "data-warehousing",
			Description: "Distributed data lakes, event streaming, real-time analytics engines, and metadata catalogs.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC2 Type II + ISO 27001",
				AllowedCertifications:   []string{"SOC2 Type II", "ISO 27001", "HIPAA Ready"},
				MaxDebtToEquity:         1.50,
				MinRunwayMonths:         18,
				MinMarketPresenceYears:  3,
				RequiredBackingTier:     "Tier-1 Data & Infrastructure VC",
			},
			Rules: []domain.SectorRule{
				{
					ID:          "srl_dw_1",
					Dimension:   domain.DimensionComplianceSecurity,
					Title:       "Columnar Data Encryption & Key Management (BYOK)",
					Instruction: "Vendor must support customer-managed encryption keys (BYOK) for all persistent analytical partitions.",
					Weight:      9,
				},
			},
		},
		{
			ID:          "sec_hrtech_workforce_" + orgID,
			OrgID:       orgID,
			Name:        "HR Tech, Payroll & Workforce Management",
			Slug:        "hrtech-workforce",
			Description: "Global payroll calculation, employee benefits, applicant tracking, and workforce identity.",
			Parameters: domain.SectorParameters{
				RequiredComplianceLevel: "SOC1 Type II + SOC2 Type II + GDPR",
				AllowedCertifications:   []string{"SOC1 Type II", "SOC2 Type II", "ISO 27001", "GDPR Compliant"},
				MaxDebtToEquity:         1.30,
				MinRunwayMonths:         18,
				MinMarketPresenceYears:  3,
				RequiredBackingTier:     "HR Tech Growth Equity",
			},
			Rules: []domain.SectorRule{
				{
					ID:            "srl_hr_1",
					Dimension:     domain.DimensionComplianceSecurity,
					Title:         "Cross-Border Payroll Tax Compliance & PII Isolation",
					Instruction:   "Platform must guarantee statutory local tax calculation compliance across all operating tax jurisdictions.",
					Weight:        10,
					IsDealbreaker: true,
				},
			},
		},
	}

	for _, sec := range taxonomy {
		if !hasSlug(sec.Slug) {
			_ = store.UpsertSector(ctx, sec)
		}
	}
}
