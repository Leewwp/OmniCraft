package rageval

import (
	"fmt"
	"sort"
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

// RefusalSplitReport is the four-cell refusal table for one split (or for
// the overall total). Cells are listed in RefusalCellOrder; Answerable and
// Unanswerable are the denominators. Cases = Answerable + Unanswerable +
// Invalid, so no row is silently dropped.
type RefusalSplitReport struct {
	Split                string       `json:"split"`
	Cases                int          `json:"cases"`
	Invalid              int          `json:"invalid"`
	Answerable           int          `json:"answerable"`
	Unanswerable         int          `json:"unanswerable"`
	AnsweredAnswerable   int          `json:"answered_answerable"`
	RefusedAnswerable    int          `json:"refused_answerable"`
	AnsweredUnanswerable int          `json:"answered_unanswerable"`
	RefusedUnanswerable  int          `json:"refused_unanswerable"`
	Rates                RefusalRates `json:"rates"`
	NotComputable        []string     `json:"not_computable"`
}

// OrderedCells returns the four cells in canonical report order.
func (s RefusalSplitReport) OrderedCells() []RefusalCellCount {
	return []RefusalCellCount{
		{Cell: RefusalCellAnsweredAnswerable, Count: s.AnsweredAnswerable},
		{Cell: RefusalCellRefusedAnswerable, Count: s.RefusedAnswerable},
		{Cell: RefusalCellAnsweredUnanswerable, Count: s.AnsweredUnanswerable},
		{Cell: RefusalCellRefusedUnanswerable, Count: s.RefusedUnanswerable},
	}
}

// RefusalAnomaly describes a non-aggregate diagnostic for one invalid row.
// It contains only identity-free diagnostic metadata, never answer text.
type RefusalAnomaly struct {
	CaseKey string `json:"case_key"`
	Split   string `json:"split"`
	Field   string `json:"field"`
	Value   string `json:"value"`
	Reason  string `json:"reason"`
}

// RefusalReport is the offline stratified refusal report derived from a
// frozen PR-gate snapshot. Splits are ordered dev, test, any other present
// splits sorted, then overall.
type RefusalReport struct {
	SchemaVersion string               `json:"schema_version"`
	Source        RefusalReportSource  `json:"source"`
	Splits        []RefusalSplitReport `json:"splits"`
	Anomalies     []RefusalAnomaly     `json:"anomalies"`
}

var knownRefusalAnswerStatuses = map[string]bool{
	"answered":    true,
	"no_evidence": true,
}

var knownRefusalAnswerKinds = map[string]bool{
	"grounded_content":   true,
	"conversational":     true,
	"publish_suggestion": true,
	"no_evidence":        true,
}

// BuildRefusalReport derives the stratified four-cell refusal report from a
// frozen PR-gate snapshot. It reuses the gate's frozen input shape and refusal
// semantics (layer == no_answer is unanswerable; answer_status or answer_kind
// == no_evidence marks a refusal). Structural problems fail explicitly;
// unknown row states are kept as invalid rows with separate anomalies.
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
		if c.Split == "overall" {
			return nil, fmt.Errorf("refusal report: case %q uses reserved split %q", c.CaseKey, c.Split)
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

	splitSet := map[string]bool{"dev": true, "test": true}
	for _, c := range snap.Cases {
		splitSet[c.Split] = true
	}
	extra := make([]string, 0, len(splitSet))
	for s := range splitSet {
		if s != "dev" && s != "test" {
			extra = append(extra, s)
		}
	}
	sort.Strings(extra)
	splitOrder := append([]string{"dev", "test"}, extra...)
	splitOrder = append(splitOrder, "overall")

	reports := make(map[string]*RefusalSplitReport, len(splitOrder))
	for _, name := range splitOrder {
		reports[name] = &RefusalSplitReport{Split: name, NotComputable: []string{}}
	}
	overall := reports["overall"]

	var anomalies []RefusalAnomaly
	for _, c := range snap.Cases {
		s := reports[c.Split]
		s.Cases++
		overall.Cases++

		if !knownRefusalAnswerStatuses[c.AnswerStatus] {
			s.Invalid++
			overall.Invalid++
			anomalies = append(anomalies, RefusalAnomaly{
				CaseKey: c.CaseKey,
				Split:   c.Split,
				Field:   "answer_status",
				Value:   c.AnswerStatus,
				Reason:  "unknown answer_status",
			})
			continue
		}
		if !knownRefusalAnswerKinds[c.AnswerKind] {
			s.Invalid++
			overall.Invalid++
			anomalies = append(anomalies, RefusalAnomaly{
				CaseKey: c.CaseKey,
				Split:   c.Split,
				Field:   "answer_kind",
				Value:   c.AnswerKind,
				Reason:  "unknown answer_kind",
			})
			continue
		}

		answerable := c.Layer != goldNoAnswerLayer
		refused := c.refused()
		for _, target := range []*RefusalSplitReport{s, overall} {
			if answerable {
				target.Answerable++
				if refused {
					target.RefusedAnswerable++
				} else {
					target.AnsweredAnswerable++
				}
			} else {
				target.Unanswerable++
				if refused {
					target.RefusedUnanswerable++
				} else {
					target.AnsweredUnanswerable++
				}
			}
		}
	}

	outSplits := make([]RefusalSplitReport, 0, len(splitOrder))
	for _, name := range splitOrder {
		finalizeRefusalSplit(reports[name])
		outSplits = append(outSplits, *reports[name])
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
	if s.Answerable > 0 {
		nonRefusal := float64(s.AnsweredAnswerable) / float64(s.Answerable)
		refusal := float64(s.RefusedAnswerable) / float64(s.Answerable)
		s.Rates.AnswerableNonRefusalRate = &nonRefusal
		s.Rates.AnswerableRefusalRate = &refusal
	} else {
		s.NotComputable = append(s.NotComputable, "answerable_non_refusal_rate", "answerable_refusal_rate")
	}
	if s.Unanswerable > 0 {
		nonRefusal := float64(s.AnsweredUnanswerable) / float64(s.Unanswerable)
		refusal := float64(s.RefusedUnanswerable) / float64(s.Unanswerable)
		s.Rates.UnanswerableNonRefusalRate = &nonRefusal
		s.Rates.UnanswerableRefusalRate = &refusal
	} else {
		s.NotComputable = append(s.NotComputable, "unanswerable_non_refusal_rate", "unanswerable_refusal_rate")
	}
}
