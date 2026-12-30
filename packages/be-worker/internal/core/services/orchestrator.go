package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"evals.local/shared/core/domain"
	sharedports "evals.local/shared/core/ports"
	sharedsvc "evals.local/shared/core/services"
)

type EvaluationOrchestrator struct {
	store         sharedports.DatastorePort
	models        *sharedsvc.ModelManager
	compiler      *sharedsvc.TeamCompiler
	llm           sharedports.LLMClientPort
	storage       sharedports.FileStoragePort
	leaseDuration time.Duration
	maxAttempts   int
}

func NewEvaluationOrchestrator(
	store sharedports.DatastorePort,
	models *sharedsvc.ModelManager,
	compiler *sharedsvc.TeamCompiler,
	llm sharedports.LLMClientPort,
	storage sharedports.FileStoragePort,
) *EvaluationOrchestrator {
	return &EvaluationOrchestrator{
		store:         store,
		models:        models,
		compiler:      compiler,
		llm:           llm,
		storage:       storage,
		leaseDuration: 4 * time.Minute,
		maxAttempts:   3,
	}
}

// ProcessNextBatch claims up to `batchSize` (~3) pending evaluations and executes them concurrently.
func (o *EvaluationOrchestrator) ProcessNextBatch(ctx context.Context, workerID string, batchSize int) (int, error) {
	if batchSize <= 0 {
		batchSize = 3
	}
	claimed, err := o.store.ClaimPendingEvaluations(ctx, workerID, batchSize, o.leaseDuration, o.maxAttempts)
	if err != nil {
		return 0, err
	}
	if len(claimed) == 0 {
		return 0, nil
	}

	log.Printf("[%s] claimed %d evaluation(s) for execution", workerID, len(claimed))
	var wg sync.WaitGroup
	for _, run := range claimed {
		runCopy := run
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := o.executeSingleEvaluation(ctx, workerID, runCopy); err != nil {
				log.Printf("[%s] evaluation %s failed: %v", workerID, runCopy.ID, err)
				_ = o.store.FailEvaluationRun(context.Background(), runCopy.ID, err.Error())
			}
		}()
	}
	wg.Wait()
	return len(claimed), nil
}

func (o *EvaluationOrchestrator) executeSingleEvaluation(ctx context.Context, workerID string, run domain.EvaluationRun) error {
	// Heartbeat lease renewal while this evaluation executes
	hbCtx, stopHB := context.WithCancel(ctx)
	defer stopHB()
	go func() {
		ticker := time.NewTicker(o.leaseDuration / 3)
		defer ticker.Stop()
		for {
			select {
			case <-hbCtx.Done():
				return
			case <-ticker.C:
				_ = o.store.RenewEvaluationLease(hbCtx, run.ID, workerID, o.leaseDuration)
			}
		}
	}()

	// 1. Load 4-layer configuration hierarchy + Org AI Guardrails + Templates
	org, _ := o.store.OrganizationByID(ctx, run.OrgID)
	aiSettings := domain.OrgAISettings{}.Normalized()
	if org != nil {
		aiSettings = org.AISettings.Normalized()
	}

	proc, err := o.store.ProcurementByID(ctx, run.OrgID, run.ProcurementID)
	if err != nil {
		return fmt.Errorf("load procurement: %w", err)
	}
	company, err := o.store.CandidateCompanyByID(ctx, run.OrgID, run.CompanyID)
	if err != nil {
		return fmt.Errorf("load candidate company: %w", err)
	}
	client, _ := o.store.ClientByID(ctx, run.OrgID, proc.ClientID)
	var contract *domain.ContractPlan
	if proc.ContractID != "" {
		contracts, _ := o.store.ListContracts(ctx, run.OrgID, proc.ClientID)
		for i := range contracts {
			if contracts[i].ID == proc.ContractID {
				contract = &contracts[i]
				break
			}
		}
	} else {
		// Fall back to first ACTIVE contract for client if unlinked so tier conditions work naturally
		contracts, _ := o.store.ListContracts(ctx, run.OrgID, proc.ClientID)
		for i := range contracts {
			if contracts[i].Status == "ACTIVE" {
				contract = &contracts[i]
				break
			}
		}
	}

	sectorID := company.SectorID
	if sectorID == "" {
		sectorID = proc.DefaultSectorID
	}
	var sector *domain.Sector
	if sectorID != "" {
		sector, _ = o.store.SectorByID(ctx, run.OrgID, sectorID)
	}

	baseRules, _ := o.store.ListBaseRules(ctx, run.OrgID)
	ruleGroups, _ := o.store.ListRuleGroups(ctx, run.OrgID)
	orgConcerns, _ := o.store.ListOrgAuditConcerns(ctx, run.OrgID)
	agentTemplates, _ := o.store.ListAgentTemplates(ctx, run.OrgID)
	teamTemplates, _ := o.store.ListTeamTemplates(ctx, run.OrgID)

	// 2. Compile bounded AutoGen AI Team Plan
	plan, err := o.compiler.Compile(ctx, sharedsvc.CompileTeamInput{
		OrgID:                   run.OrgID,
		OrgAISettings:           aiSettings,
		RequestedTeamTemplateID: run.RequestedTeamTemplateID,
		AgentTemplates:          agentTemplates,
		TeamTemplates:           teamTemplates,
		RuleGroups:              ruleGroups,
		OrgAuditConcerns:        orgConcerns,
		BaseRules:               baseRules,
		Sector:                  sector,
		Client:                  client,
		Contract:                contract,
		Procurement:             *proc,
		Company:                 *company,
	})
	if err != nil {
		return fmt.Errorf("compile ai team plan: %w", err)
	}
	if err := o.store.SaveEvaluationTeamPlan(ctx, run.ID, *plan); err != nil {
		return err
	}

	// Pre-register initial round agent runs so live UI inspection sees the exact bounded team immediately
	for _, gt := range plan.Gates {
		_ = o.store.UpsertEvaluationAgentRun(ctx, &domain.EvaluationAgentRun{
			EvaluationID:  run.ID,
			SlotKey:       gt.SlotKey,
			AgentTitle:    gt.AgentTitle,
			Archetype:     domain.ArchetypeDecisionGate,
			Dimension:     gt.Dimension,
			IsSynthesizer: false,
			RoundNumber:   0,
			ModelUsed:     gt.ResolvedModelName,
			ProviderUsed:  gt.Provider,
			Status:        "RUNNING",
			AppliedRules:  gt.AppliedRules,
		})
	}
	for _, sp := range plan.Specialists {
		_ = o.store.UpsertEvaluationAgentRun(ctx, &domain.EvaluationAgentRun{
			EvaluationID:    run.ID,
			SlotKey:         sp.SlotKey,
			AgentTitle:      sp.AgentTitle,
			Archetype:       domain.ArchetypeResearcher,
			Dimension:       sp.Dimension,
			IsSynthesizer:   false,
			RoundNumber:     1,
			ModelUsed:       sp.ResolvedModelName,
			ProviderUsed:    sp.Provider,
			Status:          "RUNNING",
			AppliedRules:    sp.AppliedRules,
			AppliedConcerns: sp.AppliedConcerns,
		})
	}
	for _, aud := range plan.Auditors {
		_ = o.store.UpsertEvaluationAgentRun(ctx, &domain.EvaluationAgentRun{
			EvaluationID:    run.ID,
			SlotKey:         aud.SlotKey,
			AgentTitle:      aud.AgentTitle,
			Archetype:       domain.ArchetypeAuditor,
			Dimension:       aud.Dimension,
			IsSynthesizer:   false,
			RoundNumber:     1,
			ModelUsed:       aud.ResolvedModelName,
			ProviderUsed:    aud.Provider,
			Status:          "PENDING",
			AppliedRules:    aud.AppliedRules,
			AppliedConcerns: aud.AppliedConcerns,
		})
	}
	_ = o.store.UpsertEvaluationAgentRun(ctx, &domain.EvaluationAgentRun{
		EvaluationID:    run.ID,
		SlotKey:         plan.Synthesizer.SlotKey,
		AgentTitle:      plan.Synthesizer.AgentTitle,
		Archetype:       domain.ArchetypeCoordinator,
		Dimension:       plan.Synthesizer.Dimension,
		IsSynthesizer:   true,
		RoundNumber:     1,
		ModelUsed:       plan.Synthesizer.ResolvedModelName,
		ProviderUsed:    plan.Synthesizer.Provider,
		Status:          "PENDING",
		AppliedRules:    plan.Synthesizer.AppliedRules,
		AppliedConcerns: plan.Synthesizer.AppliedConcerns,
	})

	// 2b. Stage 0: Execute System-1 Probability Gatekeepers (Jev-like models) before System-2 Researchers
	var gateOutputs []domain.EvaluationAgentRun
	var gateDigest strings.Builder
	gateHardFailed := false
	if len(plan.Gates) > 0 {
		gateDigest.WriteString("\n=== STAGE 0 — SYSTEM-1 CALIBRATED PROBABILITY GATE SIGNALS ===\n")
		for _, gt := range plan.Gates {
			ar, _, gErr := o.runAgentTask(ctx, run.OrgID, run.ID, gt, 0, "")
			if gErr != nil {
				return gErr
			}
			gateOutputs = append(gateOutputs, *ar)
			sc := 0
			if ar.Score != nil {
				sc = *ar.Score
			}
			fmt.Fprintf(&gateDigest, "\n--- %s | Probability Verdict: %s (%d/100) ---\n%s\n",
				ar.AgentTitle, ar.Verdict, sc, ar.FindingsMarkdown)
			if ar.Verdict == "FAIL" {
				gateHardFailed = true
			}
		}
	}

	// Cost-optimization Short-Circuit: when a Jev Probability Gate detects a high-confidence Dealbreaker failure,
	// skip expensive System-2 Researchers / Multi-Round Auditor LLM tokens and finalize immediately.
	if gateHardFailed && plan.EnableGateShortCircuit && len(gateOutputs) > 0 {
		lastGate := gateOutputs[len(gateOutputs)-1]
		sc := 35
		if lastGate.Score != nil {
			sc = *lastGate.Score
		}
		flags := append([]string{"Short-circuited System-2 LLM calls: High-confidence dealbreaker failure detected by System-1 Probability Gate"}, lastGate.RiskFlags...)
		execSummary := fmt.Sprintf(
			"%s failed Stage-0 System-1 Probability Gate (%d/100). Expensive System-2 reasoning & debate LLM calls were automatically short-circuited to save compute cost.",
			company.Name, sc,
		)
		synthSkipped := domain.EvaluationAgentRun{
			EvaluationID:     run.ID,
			SlotKey:          plan.Synthesizer.SlotKey,
			AgentTitle:       plan.Synthesizer.AgentTitle + " (Short-Circuited by Probability Gate)",
			Archetype:        domain.ArchetypeCoordinator,
			Dimension:        plan.Synthesizer.Dimension,
			IsSynthesizer:    true,
			RoundNumber:      0,
			ModelUsed:        lastGate.ModelUsed,
			ProviderUsed:     lastGate.ProviderUsed,
			Status:           "COMPLETED",
			Score:            &sc,
			Verdict:          "REJECTED",
			FindingsMarkdown: "> **Cost-Saving Short-Circuit Active:** Stage-0 System-1 Probability Gatekeeper flagged a high-confidence Dealbreaker failure, bypassing downstream generative LLM tokens.\n\n" + lastGate.FindingsMarkdown,
			RiskFlags:        flags,
			AppliedRules:     plan.Synthesizer.AppliedRules,
		}
		_ = o.store.UpsertEvaluationAgentRun(ctx, &synthSkipped)

		orgName := ""
		if org != nil {
			orgName = org.Name
		}
		stdOut := sharedsvc.NormalizeStandardizedOutput(nil, company, plan, sc, "REJECTED", execSummary)
		pdfBytes := sharedsvc.BuildEvaluationReportPDF(sharedsvc.EvaluationReportPDFInput{
			OrgName:              orgName,
			WorkerID:             workerID,
			GeneratedAt:          time.Now().UTC(),
			Procurement:          proc,
			Company:              company,
			Plan:                 plan,
			DebateRoundsExecuted: 0,
			OverallScore:         sc,
			Verdict:              "REJECTED",
			Eligible:             false,
			ExecutiveSummary:     execSummary,
			StandardizedOutput:   stdOut,
			RiskFlags:            flags,
			ResearchRuns:         gateOutputs,
			AuditRuns:            nil,
			SynthesizerRun:       synthSkipped,
		})
		fileID := domain.NewID("fil")
		safeComp := strings.ReplaceAll(strings.ToLower(company.Name), " ", "-")
		fileName := fmt.Sprintf("AI-Evaluation-Report-%s-gate.pdf", safeComp)
		storageKey := fmt.Sprintf("%s/%s/%s_%s", run.OrgID, run.ProcurementID, fileID, fileName)
		reportFileID := ""
		if sizeBytes, saveErr := o.storage.Save(ctx, storageKey, bytes.NewReader(pdfBytes)); saveErr == nil {
			fileRec := &domain.ProcurementFile{
				ID: fileID, OrgID: run.OrgID, ProcurementID: run.ProcurementID, CompanyID: run.CompanyID,
				EvaluationID: run.ID, FileName: fileName, MimeType: "application/pdf", SizeBytes: sizeBytes,
				StorageKey: storageKey, Category: "EVALUATION_DOSSIER",
				UploadedBy: "System-1 Probability Gate (worker pod: " + workerID + ")",
			}
			if o.store.CreateFileRecord(ctx, fileRec) == nil {
				reportFileID = fileID
			}
		}
		run.DebateRoundsExecuted = 0
		run.OverallScore = &sc
		run.Verdict = "REJECTED"
		run.EligibilityRecommended = false
		run.ExecutiveSummary = execSummary
		run.StandardizedOutput = &stdOut
		run.RiskFlags = flags
		run.ReportFileID = reportFileID
		return o.store.CompleteEvaluationRun(ctx, &run)
	}

	// 3. Round 1: Execute Researcher Agents concurrently (passing any Stage-0 Probability Gate signals)
	latestResearchOutputs, err := o.runResearchersParallel(ctx, run.OrgID, run.ID, plan.Specialists, 1, gateDigest.String())
	if err != nil {
		return err
	}

	var allResearchHistory []domain.EvaluationAgentRun
	allResearchHistory = append(allResearchHistory, gateOutputs...)
	allResearchHistory = append(allResearchHistory, latestResearchOutputs...)
	var allAuditOutputs []domain.EvaluationAgentRun
	roundsExecuted := 1

	// 4. Optional Auditor & Bounded AutoGen Debate Loop (RESEARCH_AUDIT_SYNTHESIS or BOUNDED_DEBATE)
	if len(plan.Auditors) > 0 && (plan.WorkflowMode == domain.WorkflowResearchAuditSynthesis || plan.WorkflowMode == domain.WorkflowBoundedDebate) {
		maxRounds := 1
		if plan.WorkflowMode == domain.WorkflowBoundedDebate {
			maxRounds = plan.MaxDebateRounds
			if maxRounds < 1 {
				maxRounds = 1
			}
		}

		for round := 1; round <= maxRounds; round++ {
			roundsExecuted = round
			if round > 1 {
				// Researchers respond to previous round's Red-Team Auditor critique & rebuttal questions
				prevAuditDigest := formatAuditFeedbackForRebuttal(round, allAuditOutputs)
				rebuttals, rErr := o.runResearchersParallel(ctx, run.OrgID, run.ID, plan.Specialists, round, prevAuditDigest)
				if rErr != nil {
					return rErr
				}
				latestResearchOutputs = rebuttals
				allResearchHistory = append(allResearchHistory, rebuttals...)
			}

			researchDigest := formatResearchReportsDigest(round, latestResearchOutputs)
			roundConverged := true
			for _, audTask := range plan.Auditors {
				taskCopy := audTask
				if round > 1 {
					taskCopy.SlotKey = fmt.Sprintf("%s_r%d", audTask.SlotKey, round)
					taskCopy.AgentTitle = fmt.Sprintf("%s (Round %d Review)", audTask.AgentTitle, round)
				}
				_ = o.store.UpsertEvaluationAgentRun(ctx, &domain.EvaluationAgentRun{
					EvaluationID:    run.ID,
					SlotKey:         taskCopy.SlotKey,
					AgentTitle:      taskCopy.AgentTitle,
					Archetype:       domain.ArchetypeAuditor,
					Dimension:       taskCopy.Dimension,
					IsSynthesizer:   false,
					RoundNumber:     round,
					ModelUsed:       taskCopy.ResolvedModelName,
					ProviderUsed:    taskCopy.Provider,
					Status:          "RUNNING",
					AppliedRules:    taskCopy.AppliedRules,
					AppliedConcerns: taskCopy.AppliedConcerns,
				})

				ar, parsed, aErr := o.runAgentTask(ctx, run.OrgID, run.ID, taskCopy, round, researchDigest)
				if aErr != nil {
					return aErr
				}
				allAuditOutputs = append(allAuditOutputs, *ar)
				if !parsed.Converged {
					roundConverged = false
				}
			}

			// Early-exit AutoGen debate loop once all Auditors confirm concerns are converged
			if roundConverged || round == maxRounds {
				break
			}
		}
	}

	// 5. Build full multi-agent transcript & run Lead Procurement Coordinator
	var fullTranscript strings.Builder
	if gateDigest.Len() > 0 {
		fullTranscript.WriteString(gateDigest.String())
	}
	fullTranscript.WriteString(formatResearchReportsDigest(roundsExecuted, latestResearchOutputs))
	if len(allAuditOutputs) > 0 {
		fullTranscript.WriteString("\n=== RED-TEAM AUDITOR CRITIQUES & LAYERED CONCERN VERIFICATION ===\n")
		for _, ar := range allAuditOutputs {
			sc := 0
			if ar.Score != nil {
				sc = *ar.Score
			}
			fmt.Fprintf(&fullTranscript, "\n--- %s (Round %d) | Posture: %s (%d/100) ---\n", ar.AgentTitle, ar.RoundNumber, ar.Verdict, sc)
			if len(ar.RiskFlags) > 0 {
				fmt.Fprintf(&fullTranscript, "Audit Challenges: %s\n", strings.Join(ar.RiskFlags, "; "))
			}
			fullTranscript.WriteString(ar.FindingsMarkdown + "\n")
		}
	}

	_ = o.store.UpsertEvaluationAgentRun(ctx, &domain.EvaluationAgentRun{
		EvaluationID:    run.ID,
		SlotKey:         plan.Synthesizer.SlotKey,
		AgentTitle:      plan.Synthesizer.AgentTitle,
		Archetype:       domain.ArchetypeCoordinator,
		Dimension:       plan.Synthesizer.Dimension,
		IsSynthesizer:   true,
		RoundNumber:     roundsExecuted,
		ModelUsed:       plan.Synthesizer.ResolvedModelName,
		ProviderUsed:    plan.Synthesizer.Provider,
		Status:          "RUNNING",
		AppliedRules:    plan.Synthesizer.AppliedRules,
		AppliedConcerns: plan.Synthesizer.AppliedConcerns,
	})

	synthRun, parsedSynth, err := o.runAgentTask(ctx, run.OrgID, run.ID, plan.Synthesizer, roundsExecuted, fullTranscript.String())
	if err != nil {
		return err
	}

	overallScore := 75
	if synthRun.Score != nil {
		overallScore = *synthRun.Score
	}
	verdict := synthRun.Verdict
	if verdict == "" {
		verdict = "CONDITIONAL"
	}
	eligible := verdict == "RECOMMENDED" || verdict == "CONDITIONAL"
	if parsedSynth.EligibilitySet {
		eligible = parsedSynth.EligibilityRecommended
	}

	allFlags := append([]string{}, synthRun.RiskFlags...)
	for _, aud := range allAuditOutputs {
		for _, f := range aud.RiskFlags {
			if !containsString(allFlags, f) {
				allFlags = append(allFlags, f)
			}
		}
	}
	for _, sp := range latestResearchOutputs {
		for _, f := range sp.RiskFlags {
			if !containsString(allFlags, f) {
				allFlags = append(allFlags, f)
			}
		}
	}

	execSummary := parsedSynth.ExecutiveSummary
	if execSummary == "" {
		execSummary = fmt.Sprintf("%s evaluated by %s (%d agents, %d round(s)): %s (%d/100).",
			company.Name, plan.BlueprintName, plan.TotalAgents, roundsExecuted, verdict, overallScore)
	}

	// 6. Standardize final output ({ total_score, stats, labels, synopsis }) & generate stored PDF Evaluation Report
	orgName := ""
	if org != nil {
		orgName = org.Name
	}
	stdOut := sharedsvc.NormalizeStandardizedOutput(parsedSynth.StandardizedOutput, company, plan, overallScore, verdict, execSummary)
	pdfBytes := sharedsvc.BuildEvaluationReportPDF(sharedsvc.EvaluationReportPDFInput{
		OrgName:              orgName,
		WorkerID:             workerID,
		GeneratedAt:          time.Now().UTC(),
		Procurement:          proc,
		Company:              company,
		Plan:                 plan,
		DebateRoundsExecuted: roundsExecuted,
		OverallScore:         overallScore,
		Verdict:              verdict,
		Eligible:             eligible,
		ExecutiveSummary:     execSummary,
		StandardizedOutput:   stdOut,
		RiskFlags:            allFlags,
		ResearchRuns:         allResearchHistory,
		AuditRuns:            allAuditOutputs,
		SynthesizerRun:       *synthRun,
	})
	fileID := domain.NewID("fil")
	safeComp := strings.ReplaceAll(strings.ToLower(company.Name), " ", "-")
	suffix := run.ID
	if len(suffix) > 6 {
		suffix = suffix[len(suffix)-6:]
	}
	fileName := fmt.Sprintf("AI-Evaluation-Report-%s-%s.pdf", safeComp, suffix)
	storageKey := fmt.Sprintf("%s/%s/%s_%s", run.OrgID, run.ProcurementID, fileID, fileName)
	sizeBytes, saveErr := o.storage.Save(ctx, storageKey, bytes.NewReader(pdfBytes))
	reportFileID := ""
	if saveErr == nil {
		fileRec := &domain.ProcurementFile{
			ID:            fileID,
			OrgID:         run.OrgID,
			ProcurementID: run.ProcurementID,
			CompanyID:     run.CompanyID,
			EvaluationID:  run.ID,
			FileName:      fileName,
			MimeType:      "application/pdf",
			SizeBytes:     sizeBytes,
			StorageKey:    storageKey,
			Category:      "EVALUATION_DOSSIER",
			UploadedBy:    "AI Evaluation Team (worker pod: " + workerID + ")",
		}
		if o.store.CreateFileRecord(ctx, fileRec) == nil {
			reportFileID = fileID
		}
	}

	run.DebateRoundsExecuted = roundsExecuted
	run.OverallScore = &overallScore
	run.Verdict = verdict
	run.EligibilityRecommended = eligible
	run.ExecutiveSummary = execSummary
	run.StandardizedOutput = &stdOut
	run.RiskFlags = allFlags
	run.ReportFileID = reportFileID

	if err := o.store.CompleteEvaluationRun(ctx, &run); err != nil {
		return err
	}
	log.Printf("[%s] completed evaluation %s for %s (%s, %d round(s)) -> %s (%d/100)",
		workerID, run.ID, company.Name, plan.WorkflowMode, roundsExecuted, verdict, overallScore)
	return nil
}

func (o *EvaluationOrchestrator) runResearchersParallel(
	ctx context.Context,
	orgID, evalID string,
	researchers []domain.CompiledAgentTask,
	round int,
	auditFeedback string,
) ([]domain.EvaluationAgentRun, error) {
	outputs := make([]domain.EvaluationAgentRun, len(researchers))
	var firstErr error
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i, sp := range researchers {
		idx, task := i, sp
		if round > 1 {
			task.SlotKey = fmt.Sprintf("%s_r%d", sp.SlotKey, round)
			task.AgentTitle = fmt.Sprintf("%s (Round %d Rebuttal)", sp.AgentTitle, round)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if round > 1 {
				_ = o.store.UpsertEvaluationAgentRun(ctx, &domain.EvaluationAgentRun{
					EvaluationID:    evalID,
					SlotKey:         task.SlotKey,
					AgentTitle:      task.AgentTitle,
					Archetype:       domain.ArchetypeResearcher,
					Dimension:       task.Dimension,
					IsSynthesizer:   false,
					RoundNumber:     round,
					ModelUsed:       task.ResolvedModelName,
					ProviderUsed:    task.Provider,
					Status:          "RUNNING",
					AppliedRules:    task.AppliedRules,
					AppliedConcerns: task.AppliedConcerns,
				})
			}
			ar, _, err := o.runAgentTask(ctx, orgID, evalID, task, round, auditFeedback)
			mu.Lock()
			defer mu.Unlock()
			if err != nil && firstErr == nil {
				firstErr = err
				return
			}
			if ar != nil {
				outputs[idx] = *ar
			}
		}()
	}
	wg.Wait()
	return outputs, firstErr
}

func formatResearchReportsDigest(round int, reports []domain.EvaluationAgentRun) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n=== DEBATE ROUND %d — DOMAIN RESEARCHER REPORTS ===\n", round)
	for _, ar := range reports {
		sc := 0
		if ar.Score != nil {
			sc = *ar.Score
		}
		fmt.Fprintf(&b, "\n--- %s (%s) | Score: %d/100 | Verdict: %s ---\n", ar.AgentTitle, ar.SlotKey, sc, ar.Verdict)
		if len(ar.RiskFlags) > 0 {
			fmt.Fprintf(&b, "Risk Flags: %s\n", strings.Join(ar.RiskFlags, "; "))
		}
		b.WriteString(ar.FindingsMarkdown + "\n")
	}
	return b.String()
}

func formatAuditFeedbackForRebuttal(nextRound int, audits []domain.EvaluationAgentRun) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n=== DEBATE ROUND %d REBUTTAL REQUEST FROM RED-TEAM AUDITOR ===\n", nextRound)
	b.WriteString("Review the Red-Team Auditor's challenges below and refine your domain findings, evidence citations, and score if warranted:\n")
	for _, aud := range audits {
		if aud.RoundNumber == nextRound-1 {
			fmt.Fprintf(&b, "\n--- %s | Posture: %s ---\n", aud.AgentTitle, aud.Verdict)
			if len(aud.RiskFlags) > 0 {
				fmt.Fprintf(&b, "Challenges: %s\n", strings.Join(aud.RiskFlags, "; "))
			}
			b.WriteString(aud.FindingsMarkdown + "\n")
		}
	}
	return b.String()
}

func (o *EvaluationOrchestrator) runAgentTask(
	ctx context.Context,
	orgID, evalID string,
	task domain.CompiledAgentTask,
	round int,
	extraUserAppend string,
) (*domain.EvaluationAgentRun, parsedAgentJSON, error) {
	modelCfg, err := o.models.GetModel(ctx, orgID, task.ResolvedModelID)
	if err != nil {
		bm := sharedsvc.BuiltinEvaluatorModel()
		modelCfg = &bm
	}
	if task.ResolvedReasoningEffort != "" {
		cp := *modelCfg
		cp.ReasoningEffort = task.ResolvedReasoningEffort
		modelCfg = &cp
	}
	userContent := task.UserPrompt
	if extraUserAppend != "" {
		userContent += "\n" + extraUserAppend
	}
	resp, err := o.llm.Chat(ctx, *modelCfg, []domain.ChatMessage{
		{Role: "system", Content: task.SystemPrompt},
		{Role: "user", Content: userContent},
	})
	if err != nil {
		failAR := &domain.EvaluationAgentRun{
			EvaluationID:     evalID,
			SlotKey:          task.SlotKey,
			AgentTitle:       task.AgentTitle,
			Archetype:        task.Archetype,
			Dimension:        task.Dimension,
			IsSynthesizer:    task.IsSynthesizer,
			RoundNumber:      round,
			ModelUsed:        modelCfg.Name,
			ProviderUsed:     modelCfg.Provider,
			Status:           "FAILED",
			FindingsMarkdown: "Agent execution failed: " + err.Error(),
			AppliedRules:     task.AppliedRules,
			AppliedConcerns:  task.AppliedConcerns,
		}
		_ = o.store.UpsertEvaluationAgentRun(ctx, failAR)
		return nil, parsedAgentJSON{}, err
	}

	parsed := parseAgentPayload(resp.Content, task.Archetype)
	findings := parsed.FindingsMarkdown
	if task.IsSynthesizer && parsed.ExecutiveSummary != "" && !strings.Contains(findings, parsed.ExecutiveSummary) {
		findings = "> **Executive Summary:** " + parsed.ExecutiveSummary + "\n\n" + findings
	}
	if task.Archetype == domain.ArchetypeAuditor && len(parsed.RebuttalQuestions) > 0 {
		findings += "\n\n**Rebuttal Questions for Researchers:**\n- " + strings.Join(parsed.RebuttalQuestions, "\n- ")
	}
	score := parsed.Score
	ar := &domain.EvaluationAgentRun{
		EvaluationID:     evalID,
		SlotKey:          task.SlotKey,
		AgentTitle:       task.AgentTitle,
		Archetype:        task.Archetype,
		Dimension:        task.Dimension,
		IsSynthesizer:    task.IsSynthesizer,
		RoundNumber:      round,
		ModelUsed:        resp.ModelUsed,
		ProviderUsed:     modelCfg.Provider,
		Status:           "COMPLETED",
		Score:            &score,
		Verdict:          parsed.Verdict,
		FindingsMarkdown: findings,
		ReasoningText:    resp.Reasoning,
		RiskFlags:        parsed.RiskFlags,
		AppliedRules:     task.AppliedRules,
		AppliedConcerns:  task.AppliedConcerns,
		DurationMs:       resp.DurationMs,
	}
	if err := o.store.UpsertEvaluationAgentRun(ctx, ar); err != nil {
		return nil, parsed, err
	}
	return ar, parsed, nil
}

type parsedAgentJSON struct {
	Score                  int
	Verdict                string
	Converged              bool
	EligibilityRecommended bool
	EligibilitySet         bool
	RiskFlags              []string
	RebuttalQuestions      []string
	ExecutiveSummary       string
	StandardizedOutput     *domain.StandardizedEvaluationOutput
	FindingsMarkdown       string
}

func parseAgentPayload(raw string, archetype domain.AgentArchetype) parsedAgentJSON {
	isSynth := archetype == domain.ArchetypeCoordinator
	isAuditor := archetype == domain.ArchetypeAuditor

	cleaned := strings.TrimSpace(raw)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)

	if start := strings.IndexByte(cleaned, '{'); start >= 0 {
		if end := strings.LastIndexByte(cleaned, '}'); end > start {
			candidate := cleaned[start : end+1]
			var obj struct {
				Score                  *int                                 `json:"score"`
				TotalScore             *int                                 `json:"total_score"`
				Verdict                string                               `json:"verdict"`
				Converged              *bool                                `json:"converged"`
				EligibilityRecommended *bool                                `json:"eligibilityRecommended"`
				RiskFlags              []string                             `json:"riskFlags"`
				RebuttalQuestions      []string                             `json:"rebuttalQuestions"`
				ExecutiveSummary       string                               `json:"executiveSummary"`
				StandardizedOutput     *domain.StandardizedEvaluationOutput `json:"standardized_output"`
				StandardizedOutputAlt  *domain.StandardizedEvaluationOutput `json:"standardizedOutput"`
				Stats                  []domain.StandardizedStatItem        `json:"stats"`
				Labels                 []string                             `json:"labels"`
				Synopsis               string                               `json:"synopsis"`
				FindingsMarkdown       string                               `json:"findingsMarkdown"`
			}
			if json.Unmarshal([]byte(candidate), &obj) == nil && (obj.Score != nil || obj.TotalScore != nil || obj.Verdict != "" || obj.FindingsMarkdown != "") {
				sc := 78
				if obj.Score != nil {
					sc = *obj.Score
				} else if obj.TotalScore != nil {
					sc = *obj.TotalScore
				}
				v := strings.ToUpper(strings.TrimSpace(obj.Verdict))
				if v == "" {
					switch {
					case isSynth:
						v = "CONDITIONAL"
					case isAuditor:
						v = "VERIFIED"
					default:
						v = "PASS"
					}
				}
				conv := true
				if obj.Converged != nil {
					conv = *obj.Converged
				}
				elig := v != "REJECTED" && v != "FAIL"
				eligSet := false
				if obj.EligibilityRecommended != nil {
					elig = *obj.EligibilityRecommended
					eligSet = true
				}
				md := obj.FindingsMarkdown
				if md == "" {
					md = obj.ExecutiveSummary
				}
				stdOut := obj.StandardizedOutput
				if stdOut == nil {
					stdOut = obj.StandardizedOutputAlt
				}
				if stdOut == nil && (len(obj.Stats) > 0 || len(obj.Labels) > 0 || obj.Synopsis != "") {
					stdOut = &domain.StandardizedEvaluationOutput{
						TotalScore: sc,
						Stats:      obj.Stats,
						Labels:     obj.Labels,
						Synopsis:   obj.Synopsis,
					}
				}
				return parsedAgentJSON{
					Score:                  sc,
					Verdict:                v,
					Converged:              conv,
					EligibilityRecommended: elig,
					EligibilitySet:         eligSet,
					RiskFlags:              obj.RiskFlags,
					RebuttalQuestions:      obj.RebuttalQuestions,
					ExecutiveSummary:       obj.ExecutiveSummary,
					StandardizedOutput:     stdOut,
					FindingsMarkdown:       md,
				}
			}
		}
	}

	defaultVerdict := "PASS"
	if isSynth {
		defaultVerdict = "CONDITIONAL"
	} else if isAuditor {
		defaultVerdict = "VERIFIED"
	}
	return parsedAgentJSON{
		Score:                  75,
		Verdict:                defaultVerdict,
		Converged:              true,
		EligibilityRecommended: true,
		RiskFlags:              []string{},
		FindingsMarkdown:       raw,
	}
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if strings.EqualFold(s, target) {
			return true
		}
	}
	return false
}
