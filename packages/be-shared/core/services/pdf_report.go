package services

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"time"

	"evals.local/shared/core/domain"
)

// NormalizeStandardizedOutput ensures every completed evaluation produces a rich, valid
// StandardizedEvaluationOutput ({ total_score, stats, labels, synopsis }), merging any
// Coordinator-provided dynamic stats/labels/synopsis with company & evaluation fallbacks.
func NormalizeStandardizedOutput(
	candidate *domain.StandardizedEvaluationOutput,
	company *domain.CandidateCompany,
	plan *domain.CompiledTeamPlan,
	overallScore int,
	verdict string,
	execSummary string,
) domain.StandardizedEvaluationOutput {
	out := domain.StandardizedEvaluationOutput{
		TotalScore: overallScore,
		Stats:      []domain.StandardizedStatItem{},
		Labels:     []string{},
	}

	if candidate != nil {
		if candidate.TotalScore > 0 {
			out.TotalScore = candidate.TotalScore
		}
		for _, st := range candidate.Stats {
			lbl := strings.TrimSpace(st.Label)
			val := strings.TrimSpace(st.Stat)
			if lbl != "" && val != "" {
				out.Stats = append(out.Stats, domain.StandardizedStatItem{Label: lbl, Stat: val})
			}
			if len(out.Stats) >= 6 {
				break
			}
		}
		for _, l := range candidate.Labels {
			trimmed := strings.TrimSpace(l)
			if trimmed != "" && !containsCaseInsensitive(out.Labels, trimmed) {
				out.Labels = append(out.Labels, trimmed)
			}
			if len(out.Labels) >= 8 {
				break
			}
		}
		out.Synopsis = strings.TrimSpace(candidate.Synopsis)
	}
	// Always keep total_score synchronized with final composite score when overallScore > 0
	if overallScore > 0 {
		out.TotalScore = overallScore
	}

	// Dynamic fallback stats if Coordinator did not supply custom stats
	if len(out.Stats) == 0 && company != nil {
		if company.EstimatedDebtToEquity != nil {
			out.Stats = append(out.Stats, domain.StandardizedStatItem{
				Label: "Debt/Equity",
				Stat:  fmt.Sprintf("%.2fx", *company.EstimatedDebtToEquity),
			})
		}
		if company.EstimatedRunwayMonths != nil {
			out.Stats = append(out.Stats, domain.StandardizedStatItem{
				Label: "Runway",
				Stat:  fmt.Sprintf("%dmo", *company.EstimatedRunwayMonths),
			})
		}
		if company.YearsInMarket != nil {
			out.Stats = append(out.Stats, domain.StandardizedStatItem{
				Label: "Tenure",
				Stat:  fmt.Sprintf("%dyr", *company.YearsInMarket),
			})
		}
		if len(out.Stats) < 3 && strings.TrimSpace(company.HeadcountRange) != "" {
			out.Stats = append(out.Stats, domain.StandardizedStatItem{
				Label: "Headcount",
				Stat:  company.HeadcountRange,
			})
		}
		if len(out.Stats) < 3 && plan != nil && plan.TotalAgents > 0 {
			out.Stats = append(out.Stats, domain.StandardizedStatItem{
				Label: "AI Squad",
				Stat:  fmt.Sprintf("%d agents", plan.TotalAgents),
			})
		}
	}

	// Dynamic fallback labels (compliances + posture/jurisdiction tags)
	if len(out.Labels) == 0 && company != nil {
		for _, cert := range company.ComplianceCertifications {
			c := strings.TrimSpace(cert)
			if c != "" && !containsCaseInsensitive(out.Labels, c) {
				out.Labels = append(out.Labels, c)
			}
		}
		if strings.TrimSpace(company.Country) != "" && len(out.Labels) < 6 {
			out.Labels = append(out.Labels, company.Country)
		}
		if verdict != "" && len(out.Labels) < 6 {
			out.Labels = append(out.Labels, humanizeEnum(verdict))
		}
	}

	if out.Synopsis == "" {
		syn := strings.TrimSpace(execSummary)
		if syn == "" && company != nil {
			syn = strings.TrimSpace(company.BackingSummary)
		}
		if len(syn) > 210 {
			syn = strings.TrimSpace(syn[:207]) + "..."
		}
		out.Synopsis = syn
	}

	return out
}

func containsCaseInsensitive(list []string, target string) bool {
	for _, x := range list {
		if strings.EqualFold(x, target) {
			return true
		}
	}
	return false
}

func humanizeEnum(raw string) string {
	parts := strings.Split(strings.ToLower(strings.ReplaceAll(raw, "_", " ")), " ")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

// ============================================================================
// Pure-Go Institutional PDF 1.4 Report Builder (Zero External Dependencies)
// Produces multi-page vector PDF reports ready for inline browser modal preview
// (`Content-Disposition: inline`) and direct download (`application/pdf`).
// ============================================================================

type EvaluationReportPDFInput struct {
	OrgName              string
	WorkerID             string
	GeneratedAt          time.Time
	Procurement          *domain.Procurement
	Company              *domain.CandidateCompany
	Plan                 *domain.CompiledTeamPlan
	DebateRoundsExecuted int
	OverallScore         int
	Verdict              string
	Eligible             bool
	ExecutiveSummary     string
	StandardizedOutput   domain.StandardizedEvaluationOutput
	RiskFlags            []string
	ResearchRuns         []domain.EvaluationAgentRun
	AuditRuns            []domain.EvaluationAgentRun
	SynthesizerRun       domain.EvaluationAgentRun
}

type pdfBuilder struct {
	pageW    float64
	pageH    float64
	marginX  float64
	topY     float64
	bottomY  float64
	curY     float64
	pages    []bytes.Buffer
	headerFn func(p *pdfBuilder, pageNum int)
}

func newPDFBuilder(headerFn func(p *pdfBuilder, pageNum int)) *pdfBuilder {
	pb := &pdfBuilder{
		pageW:    595.28, // A4 width in pt
		pageH:    841.89, // A4 height in pt
		marginX:  42.0,
		topY:     796.0,
		bottomY:  54.0,
		headerFn: headerFn,
	}
	pb.addPage()
	return pb
}

func (p *pdfBuilder) curBuf() *bytes.Buffer {
	return &p.pages[len(p.pages)-1]
}

func (p *pdfBuilder) contentWidth() float64 {
	return p.pageW - 2*p.marginX
}

func (p *pdfBuilder) addPage() {
	p.pages = append(p.pages, bytes.Buffer{})
	p.curY = p.topY
	if p.headerFn != nil && len(p.pages) > 1 {
		p.headerFn(p, len(p.pages))
	}
}

func (p *pdfBuilder) ensureSpace(needed float64) {
	if p.curY-needed < p.bottomY {
		p.addPage()
	}
}

func (p *pdfBuilder) fillRect(x, y, w, h, r, g, b float64) {
	buf := p.curBuf()
	fmt.Fprintf(buf, "q %.3f %.3f %.3f rg %.2f %.2f %.2f %.2f re f Q\n", r, g, b, x, y, w, h)
}

func (p *pdfBuilder) strokeRect(x, y, w, h, lineW, r, g, b float64) {
	buf := p.curBuf()
	fmt.Fprintf(buf, "q %.2f w %.3f %.3f %.3f RG %.2f %.2f %.2f %.2f re S Q\n", lineW, r, g, b, x, y, w, h)
}

func (p *pdfBuilder) fillAndStrokeRect(x, y, w, h, lineW, fr, fg, fb, sr, sg, sb float64) {
	buf := p.curBuf()
	fmt.Fprintf(buf, "q %.2f w %.3f %.3f %.3f rg %.3f %.3f %.3f RG %.2f %.2f %.2f %.2f re B Q\n",
		lineW, fr, fg, fb, sr, sg, sb, x, y, w, h)
}

func (p *pdfBuilder) drawLine(x1, y1, x2, y2, lineW, r, g, b float64) {
	buf := p.curBuf()
	fmt.Fprintf(buf, "q %.2f w %.3f %.3f %.3f RG %.2f %.2f m %.2f %.2f l S Q\n", lineW, r, g, b, x1, y1, x2, y2)
}

func (p *pdfBuilder) drawText(font string, size, x, y, r, g, b float64, text string) {
	safe := pdfEscapeText(text)
	if safe == "" {
		return
	}
	buf := p.curBuf()
	fmt.Fprintf(buf, "q %.3f %.3f %.3f rg BT /%s %.2f Tf 1 0 0 1 %.2f %.2f Tm (%s) Tj ET Q\n",
		r, g, b, font, size, x, y, safe)
}

func (p *pdfBuilder) writeWrapped(font string, size, lineGap, x, maxWidth, r, g, b float64, text string) {
	lines := wrapPDFText(text, size, maxWidth)
	for _, ln := range lines {
		p.ensureSpace(lineGap + 2)
		p.drawText(font, size, x, p.curY, r, g, b, ln)
		p.curY -= lineGap
	}
}

// BuildEvaluationReportPDF renders a complete, multi-page institutional PDF dossier.
func BuildEvaluationReportPDF(in EvaluationReportPDFInput) []byte {
	genAt := in.GeneratedAt
	if genAt.IsZero() {
		genAt = time.Now().UTC()
	}
	compName := "Candidate Vendor"
	if in.Company != nil && in.Company.Name != "" {
		compName = in.Company.Name
	}
	procTitle := "Procurement Evaluation"
	procCode := "PRC"
	if in.Procurement != nil {
		if in.Procurement.Title != "" {
			procTitle = in.Procurement.Title
		}
		if in.Procurement.Code != "" {
			procCode = in.Procurement.Code
		}
	}
	sectorName := "General Commercial"
	teamName := "AI Evaluation Team"
	workflowMode := "RESEARCH_AUDIT_SYNTHESIS"
	totalAgents := 4
	if in.Plan != nil {
		if in.Plan.SectorName != "" {
			sectorName = in.Plan.SectorName
		}
		if in.Plan.BlueprintName != "" {
			teamName = in.Plan.BlueprintName
		}
		if in.Plan.WorkflowMode != "" {
			workflowMode = string(in.Plan.WorkflowMode)
		}
		if in.Plan.TotalAgents > 0 {
			totalAgents = in.Plan.TotalAgents
		}
	}

	std := NormalizeStandardizedOutput(&in.StandardizedOutput, in.Company, in.Plan, in.OverallScore, in.Verdict, in.ExecutiveSummary)

	pb := newPDFBuilder(func(p *pdfBuilder, _ int) {
		// Subtle running header on continuation pages
		p.drawText("F2", 8.5, p.marginX, 814, 0.25, 0.30, 0.45, fmt.Sprintf("%s  |  %s (%s)", compName, procTitle, procCode))
		p.drawLine(p.marginX, 807, p.pageW-p.marginX, 807, 0.6, 0.82, 0.85, 0.90)
		p.curY = 788
	})

	// --- PAGE 1 TOP EXECUTIVE BANNER ---
	bannerH := 104.0
	bannerY := pb.pageH - bannerH - 24.0
	pb.fillRect(pb.marginX, bannerY, pb.contentWidth(), bannerH, 0.08, 0.11, 0.21)

	orgLabel := "AI VENDOR EVALUATION & PROCUREMENT DOSSIER"
	if strings.TrimSpace(in.OrgName) != "" {
		orgLabel = strings.ToUpper(strings.TrimSpace(in.OrgName)) + "  •  AI PROCUREMENT EVALUATION REPORT"
	}
	pb.drawText("F2", 8.0, pb.marginX+18, bannerY+bannerH-22, 0.56, 0.68, 0.98, orgLabel)
	pb.drawText("F2", 18.0, pb.marginX+18, bannerY+bannerH-45, 1.0, 1.0, 1.0, truncateStr(compName, 44))
	pb.drawText("F1", 9.5, pb.marginX+18, bannerY+bannerH-63, 0.80, 0.85, 0.94,
		truncateStr(fmt.Sprintf("Procurement: %s (%s)", procTitle, procCode), 66))
	pb.drawText("F1", 8.5, pb.marginX+18, bannerY+bannerH-80, 0.64, 0.71, 0.84,
		truncateStr(fmt.Sprintf("Sector: %s  |  Generated: %s UTC  |  Pod: %s",
			sectorName, genAt.UTC().Format("2006-01-02 15:04"), nonEmpty(in.WorkerID, "local")), 78))

	// Score & Verdict Callout Box inside Banner (right side)
	vr, vg, vb := verdictRGB(in.Verdict)
	boxW, boxH := 116.0, 72.0
	boxX := pb.pageW - pb.marginX - boxW - 16
	boxY := bannerY + (bannerH-boxH)/2
	pb.fillAndStrokeRect(boxX, boxY, boxW, boxH, 1.0, 0.12, 0.16, 0.29, vr, vg, vb)
	pb.drawText("F2", 21.0, boxX+14, boxY+43, vr, vg, vb, fmt.Sprintf("%d / 100", std.TotalScore))
	pb.drawText("F2", 8.5, boxX+14, boxY+26, 0.95, 0.97, 1.0, strings.ToUpper(nonEmpty(in.Verdict, "EVALUATED")))
	eligLabel := "Next Step: Not Eligible"
	if in.Eligible {
		eligLabel = "Next Step: Eligible"
	}
	pb.drawText("F1", 7.8, boxX+14, boxY+12, 0.74, 0.80, 0.90, eligLabel)

	pb.curY = bannerY - 22

	// --- SECTION 1: STANDARDIZED VENDOR SCORECARD (Stats + Labels + Synopsis) ---
	pb.drawSectionHeading("1. Standardized Vendor Scorecard")

	if len(std.Stats) > 0 {
		cols := len(std.Stats)
		if cols > 4 {
			cols = 4
		}
		gap := 10.0
		cardW := (pb.contentWidth() - float64(cols-1)*gap) / float64(cols)
		cardH := 44.0

		for idx := 0; idx < len(std.Stats); idx += cols {
			pb.ensureSpace(cardH + 10)
			rowEnd := idx + cols
			if rowEnd > len(std.Stats) {
				rowEnd = len(std.Stats)
			}
			rowY := pb.curY - cardH + 8
			for cIdx, st := range std.Stats[idx:rowEnd] {
				cx := pb.marginX + float64(cIdx)*(cardW+gap)
				pb.fillAndStrokeRect(cx, rowY, cardW, cardH, 0.7, 0.96, 0.97, 0.99, 0.82, 0.85, 0.91)
				pb.drawText("F2", 7.5, cx+10, rowY+cardH-15, 0.38, 0.44, 0.56, strings.ToUpper(truncateStr(st.Label, 22)))
				pb.drawText("F2", 12.0, cx+10, rowY+10, 0.09, 0.12, 0.22, truncateStr(st.Stat, 18))
			}
			pb.curY = rowY - 12
		}
	}

	if len(std.Labels) > 0 {
		pb.ensureSpace(22)
		pb.drawText("F2", 8.5, pb.marginX, pb.curY, 0.25, 0.30, 0.45, "Verified Signals & Compliances:")
		pb.curY -= 13
		badgeLine := "[ " + strings.Join(std.Labels, " ]   [ ") + " ]"
		pb.writeWrapped("F2", 8.5, 12.5, pb.marginX, pb.contentWidth(), 0.18, 0.28, 0.62, badgeLine)
		pb.curY -= 4
	}

	// Synopsis & Executive Summary Box
	synopsisText := std.Synopsis
	if in.ExecutiveSummary != "" && !strings.EqualFold(in.ExecutiveSummary, std.Synopsis) {
		synopsisText = std.Synopsis + "\n" + in.ExecutiveSummary
	}
	if synopsisText != "" {
		synLines := wrapPDFText(synopsisText, 9.5, pb.contentWidth()-24)
		boxHeight := float64(len(synLines))*13.5 + 22.0
		pb.ensureSpace(boxHeight + 10)
		boxBottom := pb.curY - boxHeight + 10
		pb.fillAndStrokeRect(pb.marginX, boxBottom, pb.contentWidth(), boxHeight, 0.8, 0.95, 0.97, 1.0, 0.72, 0.79, 0.94)
		pb.drawText("F2", 8.5, pb.marginX+12, boxBottom+boxHeight-14, 0.16, 0.25, 0.58, "EXECUTIVE SYNOPSIS")
		ty := boxBottom + boxHeight - 28
		for _, ln := range synLines {
			pb.drawText("F1", 9.5, pb.marginX+12, ty, 0.12, 0.15, 0.24, ln)
			ty -= 13.5
		}
		pb.curY = boxBottom - 16
	}

	// --- SECTION 2: CONSOLIDATED RISK FLAGS ---
	if len(in.RiskFlags) > 0 {
		pb.drawSectionHeading(fmt.Sprintf("2. Consolidated Risk Flags & Audit Challenges (%d)", len(in.RiskFlags)))
		for _, rf := range in.RiskFlags {
			pb.writeBullet(rf, 0.55, 0.22, 0.08)
		}
		pb.curY -= 8
	}

	// --- SECTION 3: AI EVALUATION TEAM & MANDATE METADATA ---
	pb.drawSectionHeading("3. AI Evaluation Team & Mandate Configuration")
	rounds := in.DebateRoundsExecuted
	if rounds <= 0 {
		rounds = 1
	}
	pb.writeWrapped("F1", 9.2, 13.0, pb.marginX, pb.contentWidth(), 0.18, 0.22, 0.30,
		fmt.Sprintf("Team Blueprint: %s  |  Workflow: %s  |  Squad Size: %d agents  |  Rounds: %d",
			teamName, humanizeEnum(workflowMode), totalAgents, rounds))
	if in.Plan != nil && in.Plan.TeamSelectionReason != "" {
		pb.writeWrapped("F3", 8.8, 12.5, pb.marginX, pb.contentWidth(), 0.34, 0.40, 0.52,
			"Team Selection Basis: "+in.Plan.TeamSelectionReason)
	}
	if in.Procurement != nil && strings.TrimSpace(in.Procurement.ClientExpectations) != "" {
		pb.curY -= 3
		pb.writeWrapped("F1", 9.0, 12.8, pb.marginX, pb.contentWidth(), 0.22, 0.26, 0.34,
			"Client Mandate: "+strings.TrimSpace(in.Procurement.ClientExpectations))
	}
	pb.curY -= 10

	// --- SECTION 4: BOUNDED MULTI-AGENT FINDINGS & LAYERED RULE TRACES ---
	pb.drawSectionHeading("4. Individual AI Agent Findings & Rule Trace")

	var allRuns []domain.EvaluationAgentRun
	allRuns = append(allRuns, in.ResearchRuns...)
	allRuns = append(allRuns, in.AuditRuns...)
	if in.SynthesizerRun.AgentTitle != "" || in.SynthesizerRun.FindingsMarkdown != "" {
		allRuns = append(allRuns, in.SynthesizerRun)
	}

	for _, ar := range allRuns {
		pb.ensureSpace(58)
		hdrH := 22.0
		hdrY := pb.curY - hdrH + 8
		pb.fillAndStrokeRect(pb.marginX, hdrY, pb.contentWidth(), hdrH, 0.6, 0.93, 0.95, 0.98, 0.78, 0.82, 0.90)

		arch := string(ar.Archetype)
		if arch == "" {
			if ar.IsSynthesizer {
				arch = "COORDINATOR"
			} else {
				arch = "RESEARCHER"
			}
		}
		titleLine := fmt.Sprintf("[%s] %s", humanizeEnum(arch), ar.AgentTitle)
		if ar.RoundNumber > 1 {
			titleLine += fmt.Sprintf(" (Round %d)", ar.RoundNumber)
		}
		pb.drawText("F2", 9.2, pb.marginX+8, hdrY+6.5, 0.10, 0.14, 0.26, truncateStr(titleLine, 62))

		scText := ar.Verdict
		if ar.Score != nil {
			scText = fmt.Sprintf("%d/100 %s", *ar.Score, ar.Verdict)
		}
		metaRight := truncateStr(fmt.Sprintf("%s  |  %s", nonEmpty(ar.ModelUsed, "builtin"), scText), 42)
		pb.drawText("F2", 8.2, pb.pageW-pb.marginX-float64(len(metaRight))*4.3-8, hdrY+6.5, 0.20, 0.30, 0.58, metaRight)
		pb.curY = hdrY - 11

		if len(ar.AppliedRules) > 0 {
			var rTitles []string
			for _, r := range ar.AppliedRules {
				rTitles = append(rTitles, fmt.Sprintf("[%s] %s", r.Layer, r.Title))
			}
			pb.writeWrapped("F3", 8.0, 11.0, pb.marginX+6, pb.contentWidth()-12, 0.38, 0.43, 0.54,
				"Applied Rules: "+strings.Join(rTitles, "  ;  "))
			pb.curY -= 2
		}
		if len(ar.AppliedConcerns) > 0 {
			var cTitles []string
			for _, c := range ar.AppliedConcerns {
				cTitles = append(cTitles, fmt.Sprintf("[%s] %s", c.Layer, c.Title))
			}
			pb.writeWrapped("F3", 8.0, 11.0, pb.marginX+6, pb.contentWidth()-12, 0.52, 0.34, 0.10,
				"Stacked Audit Concerns: "+strings.Join(cTitles, "  ;  "))
			pb.curY -= 2
		}

		pb.renderMarkdownBlock(ar.FindingsMarkdown)
		pb.curY -= 10
	}

	return pb.serialize(compName, procCode)
}

func (p *pdfBuilder) drawSectionHeading(title string) {
	p.ensureSpace(34)
	p.drawText("F2", 11.5, p.marginX, p.curY, 0.09, 0.13, 0.26, title)
	p.curY -= 6
	p.drawLine(p.marginX, p.curY, p.pageW-p.marginX, p.curY, 0.8, 0.78, 0.82, 0.90)
	p.curY -= 14
}

func (p *pdfBuilder) writeBullet(text string, r, g, b float64) {
	clean := cleanMarkdownInline(text)
	lines := wrapPDFText(clean, 9.0, p.contentWidth()-18)
	for i, ln := range lines {
		p.ensureSpace(13)
		if i == 0 {
			p.drawText("F2", 9.0, p.marginX+4, p.curY, r, g, b, "-")
		}
		p.drawText("F1", 9.0, p.marginX+14, p.curY, 0.15, 0.18, 0.26, ln)
		p.curY -= 12.5
	}
}

func (p *pdfBuilder) renderMarkdownBlock(md string) {
	for _, rawLine := range strings.Split(md, "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			p.curY -= 4
			continue
		}
		// Skip markdown table divider rows like | :--- | :---: |
		if strings.HasPrefix(line, "|") && strings.Contains(line, "---") {
			continue
		}
		switch {
		case strings.HasPrefix(line, "# "):
			clean := cleanMarkdownInline(strings.TrimPrefix(line, "# "))
			p.ensureSpace(22)
			p.drawText("F2", 11.0, p.marginX+4, p.curY, 0.10, 0.15, 0.35, clean)
			p.curY -= 15.0
		case strings.HasPrefix(line, "## "):
			clean := cleanMarkdownInline(strings.TrimPrefix(line, "## "))
			p.ensureSpace(20)
			p.drawText("F2", 10.2, p.marginX+4, p.curY, 0.12, 0.18, 0.38, clean)
			p.curY -= 14.0
		case strings.HasPrefix(line, "### "):
			clean := cleanMarkdownInline(strings.TrimPrefix(line, "### "))
			p.ensureSpace(18)
			p.drawText("F2", 9.6, p.marginX+4, p.curY, 0.14, 0.20, 0.42, clean)
			p.curY -= 13.5
		case strings.HasPrefix(line, "#### "):
			clean := cleanMarkdownInline(strings.TrimPrefix(line, "#### "))
			p.ensureSpace(16)
			p.drawText("F2", 9.0, p.marginX+4, p.curY, 0.18, 0.24, 0.46, clean)
			p.curY -= 12.5
		case strings.HasPrefix(line, "##### "), strings.HasPrefix(line, "###### "):
			clean := cleanMarkdownInline(strings.TrimLeft(line, "# "))
			p.ensureSpace(15)
			p.drawText("F2", 8.5, p.marginX+4, p.curY, 0.22, 0.28, 0.50, clean)
			p.curY -= 12.0
		case strings.HasPrefix(line, "#"):
			clean := cleanMarkdownInline(strings.TrimLeft(line, "# "))
			p.ensureSpace(15)
			p.drawText("F2", 8.5, p.marginX+4, p.curY, 0.22, 0.28, 0.50, clean)
			p.curY -= 12.0
		case strings.HasPrefix(line, "- "), strings.HasPrefix(line, "* "):
			p.writeBullet(strings.TrimSpace(line[2:]), 0.20, 0.30, 0.60)
		case strings.HasPrefix(line, "> "):
			clean := cleanMarkdownInline(strings.TrimPrefix(line, "> "))
			p.writeWrapped("F3", 8.8, 12.2, p.marginX+10, p.contentWidth()-16, 0.25, 0.32, 0.48, clean)
		case strings.HasPrefix(line, "|"):
			// Render markdown table row cleanly
			cols := strings.Split(strings.Trim(line, "|"), "|")
			for i := range cols {
				cols[i] = cleanMarkdownInline(strings.TrimSpace(cols[i]))
			}
			p.writeWrapped("F1", 8.3, 11.5, p.marginX+8, p.contentWidth()-16, 0.18, 0.22, 0.32, strings.Join(cols, "   |   "))
		default:
			p.writeWrapped("F1", 9.0, 12.5, p.marginX+4, p.contentWidth()-8, 0.15, 0.18, 0.26, cleanMarkdownInline(line))
		}
	}
}

func (p *pdfBuilder) serialize(compName, procCode string) []byte {
	totalPages := len(p.pages)
	// Stamp page footers on every page before assembling objects
	for i := range p.pages {
		buf := &p.pages[i]
		fmt.Fprintf(buf, "q 0.5 w 0.84 0.87 0.92 RG %.2f 38.00 m %.2f 38.00 l S Q\n", p.marginX, p.pageW-p.marginX)
		footerLeft := pdfEscapeText(fmt.Sprintf("Confidential Procurement Evaluation Dossier  •  %s (%s)", compName, procCode))
		footerRight := pdfEscapeText(fmt.Sprintf("Page %d of %d", i+1, totalPages))
		fmt.Fprintf(buf, "q 0.45 0.50 0.60 rg BT /F1 7.8 Tf 1 0 0 1 %.2f 26.00 Tm (%s) Tj ET Q\n", p.marginX, footerLeft)
		fmt.Fprintf(buf, "q 0.35 0.40 0.52 rg BT /F2 7.8 Tf 1 0 0 1 %.2f 26.00 Tm (%s) Tj ET Q\n", p.pageW-p.marginX-52, footerRight)
	}

	// Object numbering:
	// 1: Catalog
	// 2: Pages
	// 3: Font F1 (Helvetica)
	// 4: Font F2 (Helvetica-Bold)
	// 5: Font F3 (Helvetica-Oblique)
	// For each page i (0..N-1):
	//   pageObjID    = 6 + i*2
	//   contentObjID = 7 + i*2
	totalObjs := 5 + totalPages*2
	offsets := make([]int, totalObjs+1)

	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n%\xE2\xE3\xCF\xD3\n")

	writeObj := func(id int, body string) {
		offsets[id] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", id, body)
	}

	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")

	kids := make([]string, 0, totalPages)
	for i := 0; i < totalPages; i++ {
		kids = append(kids, fmt.Sprintf("%d 0 R", 6+i*2))
	}
	writeObj(2, fmt.Sprintf("<< /Type /Pages /Kids [ %s ] /Count %d >>", strings.Join(kids, " "), totalPages))
	writeObj(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")
	writeObj(4, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>")
	writeObj(5, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Oblique /Encoding /WinAnsiEncoding >>")

	for i := 0; i < totalPages; i++ {
		pageObjID := 6 + i*2
		contentObjID := 7 + i*2
		streamBytes := p.pages[i].Bytes()

		writeObj(pageObjID, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Resources << /Font << /F1 3 0 R /F2 4 0 R /F3 5 0 R >> >> /Contents %d 0 R >>",
			p.pageW, p.pageH, contentObjID,
		))

		offsets[contentObjID] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n<< /Length %d >>\nstream\n", contentObjID, len(streamBytes))
		out.Write(streamBytes)
		if len(streamBytes) == 0 || streamBytes[len(streamBytes)-1] != '\n' {
			out.WriteByte('\n')
		}
		out.WriteString("endstream\nendobj\n")
	}

	xrefPos := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n", totalObjs+1)
	out.WriteString("0000000000 65535 f \n")
	for id := 1; id <= totalObjs; id++ {
		fmt.Fprintf(&out, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", totalObjs+1, xrefPos)
	return out.Bytes()
}

func verdictRGB(verdict string) (float64, float64, float64) {
	switch strings.ToUpper(strings.TrimSpace(verdict)) {
	case "RECOMMENDED", "PASS", "VERIFIED":
		return 0.20, 0.83, 0.60 // Emerald
	case "REJECTED", "FAIL", "CHALLENGED":
		return 0.96, 0.36, 0.44 // Rose
	default:
		return 0.96, 0.72, 0.24 // Amber
	}
}

func cleanMarkdownInline(s string) string {
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "`", "")
	return strings.TrimSpace(s)
}

var unicodeReplacer = strings.NewReplacer(
	"•", "-",
	"–", "-",
	"—", " - ",
	"“", "\"",
	"”", "\"",
	"‘", "'",
	"’", "'",
	"→", "->",
	"↔", "<->",
	"≤", "<=",
	"≥", ">=",
	"…", "...",
)

func sanitizeWinAnsi(s string) string {
	s = unicodeReplacer.Replace(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch {
		case r >= 32 && r <= 126:
			b.WriteRune(r)
		case r >= 160 && r <= 255:
			b.WriteByte(byte(r))
		case r == '\t':
			b.WriteString("  ")
		}
	}
	return b.String()
}

func pdfEscapeText(s string) string {
	clean := sanitizeWinAnsi(s)
	var b strings.Builder
	b.Grow(len(clean) + 8)
	for i := 0; i < len(clean); i++ {
		ch := clean[i]
		switch ch {
		case '\\', '(', ')':
			b.WriteByte('\\')
			b.WriteByte(ch)
		default:
			if ch >= 128 {
				fmt.Fprintf(&b, "\\%03s", strconv.FormatInt(int64(ch), 8))
			} else {
				b.WriteByte(ch)
			}
		}
	}
	return b.String()
}

func wrapPDFText(text string, fontSize, maxWidth float64) []string {
	avgCharW := fontSize * 0.50
	if avgCharW <= 0 {
		avgCharW = 4.5
	}
	maxChars := int(maxWidth / avgCharW)
	if maxChars < 24 {
		maxChars = 24
	}

	var lines []string
	for _, para := range strings.Split(text, "\n") {
		words := strings.Fields(sanitizeWinAnsi(para))
		if len(words) == 0 {
			continue
		}
		cur := words[0]
		for _, w := range words[1:] {
			if len(cur)+1+len(w) <= maxChars {
				cur += " " + w
			} else {
				lines = append(lines, cur)
				cur = w
			}
		}
		lines = append(lines, cur)
	}
	return lines
}

func truncateStr(s string, max int) string {
	clean := sanitizeWinAnsi(strings.TrimSpace(s))
	if len(clean) <= max || max <= 3 {
		return clean
	}
	return clean[:max-3] + "..."
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}
