package rageval

import (
	"fmt"
	"strings"
)

// RefusalReportSchemaVersion identifies the offline stratified refusal report
// contract. The report is an aggregate-only artifact: it intentionally carries
// no answer text, raw prompts, credentials, or filesystem paths.
const RefusalReportSchemaVersion = "rag-refusal-report-v1"

// Refusal cell keys in their required report order:
// answerable non-refusal, answerable refusal, unanswerable non-refusal,
// unanswerable refusal.
const (
	RefusalCellAnsweredAnswerable   = "answered_answerable"
	RefusalCellRefusedAnswerable    = "refused_answerable"
	RefusalCellAnsweredUnanswerable = "answered_unanswerable"
	RefusalCellRefusedUnanswerable  = "refused_unanswerable"
)

// RefusalCellOrder is the canonical ordering of the four refusal cells.
var RefusalCellOrder = [...]string{
	RefusalCellAnsweredAnswerable,
	RefusalCellRefusedAnswerable,
	RefusalCellAnsweredUnanswerable,
	RefusalCellRefusedUnanswerable,
}

// RefusalCellCount pairs a cell key with its row count.
type RefusalCellCount struct {
	Cell  string `json:"cell"`
	Count int    `json:"count"`
}

const (
	refusalSplitDev     = "dev"
	refusalSplitTest    = "test"
	refusalSplitOverall = "overall"
)

// redactedRefusalAnomalyValue replaces malformed snapshot values in anomaly
// diagnostics so arbitrary text or filesystem paths are never echoed back.
const redactedRefusalAnomalyValue = "<redacted>"

// RefusalReportSource records the provenance and total row count of the
// frozen snapshot the report was derived from.
type RefusalReportSource struct {
	Label           string `json:"source_label"`
	DatasetChecksum string `json:"dataset_checksum"`
	Cases           int    `json:"cases"`
}

// RefusalRates holds the four derived rates. A nil pointer means the
// corresponding denominator is zero; the field name is then listed in the
// split's NotComputable slice instead of silently reporting 0 or 1.
type RefusalRates struct {
	AnswerableNonRefusalRate   *float64 `json:"answerable_non_refusal_rate"`
	AnswerableRefusalRate      *float64 `json:"answerable_refusal_rate"`
	UnanswerableNonRefusalRate *float64 `json:"unanswerable_non_refusal_rate"`
	UnanswerableRefusalRate    *float64 `json:"unanswerable_refusal_rate"`
}

// RefusalSplitReport is the four-cell refusal table for one split (dev, test
// or overall). Cells lists the four cells in RefusalCellOrder; Answerable and
// Unanswerable are the denominators. Cases = Answerable + Unanswerable +
// Invalid, so no row is silently dropped.
type RefusalSplitReport struct {
	Split                string             `json:"split"`
	Cases                int                `json:"cases"`
	Invalid              int                `json:"invalid"`
	Answerable           int                `json:"answerable"`
	Unanswerable         int                `json:"unanswerable"`
	AnsweredAnswerable   int                `json:"answered_answerable"`
	RefusedAnswerable    int                `json:"refused_answerable"`
	AnsweredUnanswerable int                `json:"answered_unanswerable"`
	RefusedUnanswerable  int                `json:"refused_unanswerable"`
	Cells                []RefusalCellCount `json:"cells"`
	Rates                RefusalRates       `json:"rates"`
	NotComputable        []string           `json:"not_computable"`
}

// OrderedCells returns the four cells in canonical report order.
func (s RefusalSplitReport) OrderedCells() []RefusalCellCount {
	counts := map[refusalCell]int{
		refusalCellAnsweredAnswerable:   s.AnsweredAnswerable,
		refusalCellRefusedAnswerable:    s.RefusedAnswerable,
		refusalCellAnsweredUnanswerable: s.AnsweredUnanswerable,
		refusalCellRefusedUnanswerable:  s.RefusedUnanswerable,
	}
	cells := make([]RefusalCellCount, 0, len(RefusalCellOrder))
	for _, cell := range RefusalCellOrder {
		cells = append(cells, RefusalCellCount{Cell: cell, Count: counts[refusalCell(cell)]})
	}
	return cells
}

// RefusalAnomaly describes a non-aggregate diagnostic for one invalid row.
// Value is either a bounded known vocabulary token or the redaction marker,
// never raw snapshot text; the report never carries answer text or paths.
type RefusalAnomaly struct {
	CaseKey string `json:"case_key"`
	Split   string `json:"split"`
	Field   string `json:"field"`
	Value   string `json:"value"`
	Reason  string `json:"reason"`
}

// RefusalReport is the offline stratified refusal report derived from a
// frozen PR-gate snapshot. Splits are ordered dev, test, then overall.
type RefusalReport struct {
	SchemaVersion string               `json:"schema_version"`
	Source        RefusalReportSource  `json:"source"`
	Splits        []RefusalSplitReport `json:"splits"`
	Anomalies     []RefusalAnomaly     `json:"anomalies"`
}

type refusalSplitAccumulator struct {
	cases   int
	invalid int
	tally   refusalCellTally
}

func (a refusalSplitAccumulator) report(split string) RefusalSplitReport {
	s := RefusalSplitReport{
		Split:                split,
		Cases:                a.cases,
		Invalid:              a.invalid,
		Answerable:           a.tally.answerable(),
		Unanswerable:         a.tally.unanswerable(),
		AnsweredAnswerable:   a.tally.AnsweredAnswerable,
		RefusedAnswerable:    a.tally.RefusedAnswerable,
		AnsweredUnanswerable: a.tally.AnsweredUnanswerable,
		RefusedUnanswerable:  a.tally.RefusedUnanswerable,
		NotComputable:        []string{},
	}
	finalizeRefusalSplit(&s)
	s.Cells = s.OrderedCells()
	return s
}

// classifyRefusalRowState validates the row's known vocabulary. Known
// non-final statuses and unknown states both fail validation (the row is
// counted as invalid, never as success); only bounded known tokens are echoed.
func classifyRefusalRowState(c PRGateCaseRow) *RefusalAnomaly {
	if _, ok := nonFinalAnswerStatuses[c.AnswerStatus]; ok {
		return &RefusalAnomaly{
			CaseKey: c.CaseKey,
			Split:   c.Split,
			Field:   "answer_status",
			Value:   c.AnswerStatus,
			Reason:  "non-final answer_status",
		}
	}
	if _, ok := finalAnswerStatuses[c.AnswerStatus]; !ok {
		return &RefusalAnomaly{
			CaseKey: c.CaseKey,
			Split:   c.Split,
			Field:   "answer_status",
			Value:   redactedRefusalAnomalyValue,
			Reason:  "unknown answer_status",
		}
	}
	if _, ok := knownAnswerKinds[c.AnswerKind]; !ok {
		return &RefusalAnomaly{
			CaseKey: c.CaseKey,
			Split:   c.Split,
			Field:   "answer_kind",
			Value:   redactedRefusalAnomalyValue,
			Reason:  "unknown answer_kind",
		}
	}
	return nil
}

// BuildRefusalReport derives the stratified four-cell refusal report from a
// frozen PR-gate snapshot. It reuses the gate's frozen input shape and refusal
// semantics (layer == no_answer is unanswerable; answer_status or answer_kind
// == no_evidence marks a refusal). Structural problems (including splits other
// than dev/test) fail explicitly; non-final or unknown row states are kept as
// invalid rows with separate anomalies.
func BuildRefusalReport(snap *PRGateSnapshot) (*RefusalReport, error) {
	if snap == nil {
		return nil, fmt.Errorf("refusal report: nil snapshot")
	}
	if len(snap.Cases) == 0 {
		return nil, fmt.Errorf("refusal report: snapshot has no cases")
	}
	if strings.TrimSpace(snap.SourceLabel) == "" {
		return nil, fmt.Errorf("refusal report: snapshot missing source_label")
	}
	if strings.TrimSpace(snap.DatasetChecksum) == "" {
		return nil, fmt.Errorf("refusal report: snapshot missing dataset_checksum")
	}

	seen := make(map[string]bool, len(snap.Cases))
	for i, c := range snap.Cases {
		if strings.TrimSpace(c.CaseKey) == "" {
			return nil, fmt.Errorf("refusal report: case row %d missing case_key", i)
		}
		if seen[c.CaseKey] {
			return nil, fmt.Errorf("refusal report: duplicate case_key %q", c.CaseKey)
		}
		seen[c.CaseKey] = true
		if strings.TrimSpace(c.Split) == "" {
			return nil, fmt.Errorf("refusal report: case %q missing split", c.CaseKey)
		}
		if c.Split != refusalSplitDev && c.Split != refusalSplitTest {
			return nil, fmt.Errorf("refusal report: case %q has unsupported split %q (want %q or %q)",
				c.CaseKey, c.Split, refusalSplitDev, refusalSplitTest)
		}
		if strings.TrimSpace(c.Layer) == "" {
			return nil, fmt.Errorf("refusal report: case %q missing layer", c.CaseKey)
		}
		if strings.TrimSpace(c.AnswerStatus) == "" {
			return nil, fmt.Errorf("refusal report: case %q missing answer_status", c.CaseKey)
		}
		if strings.TrimSpace(c.AnswerKind) == "" {
			return nil, fmt.Errorf("refusal report: case %q missing answer_kind", c.CaseKey)
		}
	}

	splitOrder := []string{refusalSplitDev, refusalSplitTest, refusalSplitOverall}
	accs := make(map[string]*refusalSplitAccumulator, len(splitOrder))
	for _, name := range splitOrder {
		accs[name] = &refusalSplitAccumulator{}
	}
	overall := accs[refusalSplitOverall]

	var anomalies []RefusalAnomaly
	for _, c := range snap.Cases {
		s := accs[c.Split]
		s.cases++
		overall.cases++

		if anomaly := classifyRefusalRowState(c); anomaly != nil {
			s.invalid++
			overall.invalid++
			anomalies = append(anomalies, *anomaly)
			continue
		}

		cell := classifyRefusalCell(c)
		s.tally.add(cell)
		overall.tally.add(cell)
	}

	outSplits := make([]RefusalSplitReport, 0, len(splitOrder))
	for _, name := range splitOrder {
		outSplits = append(outSplits, accs[name].report(name))
	}
	if anomalies == nil {
		anomalies = []RefusalAnomaly{}
	}

	return &RefusalReport{
		SchemaVersion: RefusalReportSchemaVersion,
		Source: RefusalReportSource{
			Label:           snap.SourceLabel,
			DatasetChecksum: snap.DatasetChecksum,
			Cases:           len(snap.Cases),
		},
		Splits:    outSplits,
		Anomalies: anomalies,
	}, nil
}

func finalizeRefusalSplit(s *RefusalSplitReport) {
	if nonRefusal, ok := refusalRate(s.AnsweredAnswerable, s.Answerable); ok {
		s.Rates.AnswerableNonRefusalRate = &nonRefusal
		refusal, _ := refusalRate(s.RefusedAnswerable, s.Answerable)
		s.Rates.AnswerableRefusalRate = &refusal
	} else {
		s.NotComputable = append(s.NotComputable, "answerable_non_refusal_rate", "answerable_refusal_rate")
	}
	if nonRefusal, ok := refusalRate(s.AnsweredUnanswerable, s.Unanswerable); ok {
		s.Rates.UnanswerableNonRefusalRate = &nonRefusal
		refusal, _ := refusalRate(s.RefusedUnanswerable, s.Unanswerable)
		s.Rates.UnanswerableRefusalRate = &refusal
	} else {
		s.NotComputable = append(s.NotComputable, "unanswerable_non_refusal_rate", "unanswerable_refusal_rate")
	}
}
