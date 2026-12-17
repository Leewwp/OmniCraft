package rageval

// Shared refusal status-proxy vocabulary, cell classification and rate math
// used by both the default PR gate metrics and the offline refusal report.

const (
	refusalAnswerKindGroundedContent   = "grounded_content"
	refusalAnswerKindConversational    = "conversational"
	refusalAnswerKindPublishSuggestion = "publish_suggestion"
	refusalAnswerKindNoEvidence        = "no_evidence"
)

// finalAnswerStatuses are the answer_status values that end in a final
// answer/refusal outcome and can be classified into a report cell.
var finalAnswerStatuses = map[string]struct{}{
	AnswerStatusAnswered:   {},
	AnswerStatusNoEvidence: {},
}

// nonFinalAnswerStatuses are known answer_status values that did not reach a
// final answer/refusal outcome. The refusal report records them as invalid
// rows instead of silently treating them as success or refusal.
var nonFinalAnswerStatuses = map[string]struct{}{
	AnswerStatusDegraded:  {},
	AnswerStatusProvError: {},
}

var knownAnswerKinds = map[string]struct{}{
	refusalAnswerKindGroundedContent:   {},
	refusalAnswerKindConversational:    {},
	refusalAnswerKindPublishSuggestion: {},
	refusalAnswerKindNoEvidence:        {},
}

type refusalCell string

const (
	refusalCellAnsweredAnswerable   refusalCell = RefusalCellAnsweredAnswerable
	refusalCellRefusedAnswerable    refusalCell = RefusalCellRefusedAnswerable
	refusalCellAnsweredUnanswerable refusalCell = RefusalCellAnsweredUnanswerable
	refusalCellRefusedUnanswerable  refusalCell = RefusalCellRefusedUnanswerable
)

// classifyRefusalCell maps one frozen row to its status-proxy cell:
// layer == no_answer is unanswerable; answer_status or answer_kind ==
// no_evidence is a refusal. Callers validate row vocabulary before counting
// rows for the refusal report; the gate uses the frozen input contract.
func classifyRefusalCell(c PRGateCaseRow) refusalCell {
	answerable := c.Layer != goldNoAnswerLayer
	refused := c.refused()
	switch {
	case answerable && refused:
		return refusalCellRefusedAnswerable
	case answerable:
		return refusalCellAnsweredAnswerable
	case refused:
		return refusalCellRefusedUnanswerable
	default:
		return refusalCellAnsweredUnanswerable
	}
}

type refusalCellTally struct {
	AnsweredAnswerable   int
	RefusedAnswerable    int
	AnsweredUnanswerable int
	RefusedUnanswerable  int
}

func (t *refusalCellTally) add(cell refusalCell) {
	switch cell {
	case refusalCellAnsweredAnswerable:
		t.AnsweredAnswerable++
	case refusalCellRefusedAnswerable:
		t.RefusedAnswerable++
	case refusalCellAnsweredUnanswerable:
		t.AnsweredUnanswerable++
	case refusalCellRefusedUnanswerable:
		t.RefusedUnanswerable++
	}
}

func (t refusalCellTally) answerable() int {
	return t.AnsweredAnswerable + t.RefusedAnswerable
}

func (t refusalCellTally) unanswerable() int {
	return t.AnsweredUnanswerable + t.RefusedUnanswerable
}

// refusalRate computes numerator/denominator. ok is false for a zero
// denominator so callers can report the rate as not computable instead of
// silently substituting 0 or 1.
func refusalRate(numerator, denominator int) (float64, bool) {
	if denominator <= 0 {
		return 0, false
	}
	return float64(numerator) / float64(denominator), true
}
