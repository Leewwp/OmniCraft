package rageval

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRefusalReportOnFrozenSnapshot(t *testing.T) {
	snap := loadGateSnapshot(t)
	report, err := BuildRefusalReport(snap)
	if err != nil {
		t.Fatalf("build report: %v", err)
	}

	if report.Source.Label != "sp22-e1-baseline-dev" {
		t.Fatalf("source label = %q", report.Source.Label)
	}
	wantChecksum := "sha256:e98c09112f87cec9f3b4f93fa67a70de23e4d3d05d3e0defa82c36198f785814"
	if report.Source.DatasetChecksum != wantChecksum {
		t.Fatalf("checksum = %q, want %q", report.Source.DatasetChecksum, wantChecksum)
	}
	if report.Source.Cases != len(snap.Cases) {
		t.Fatalf("source cases = %d, want %d", report.Source.Cases, len(snap.Cases))
	}

	want := []struct {
		split                    string
		cases                    int
		answerable, unanswerable int
		aa, ra, au, ru           int
		invalid                  int
	}{
		{"dev", 156, 140, 16, 132, 8, 14, 2, 0},
		{"test", 40, 36, 4, 36, 0, 4, 0, 0},
		{"overall", 196, 176, 20, 168, 8, 18, 2, 0},
	}
	if len(report.Splits) != len(want) {
		t.Fatalf("splits = %d, want %d", len(report.Splits), len(want))
	}
	for i, w := range want {
		got := report.Splits[i]
		if got.Split != w.split || got.Cases != w.cases ||
			got.Answerable != w.answerable || got.Unanswerable != w.unanswerable ||
			got.AnsweredAnswerable != w.aa || got.RefusedAnswerable != w.ra ||
			got.AnsweredUnanswerable != w.au || got.RefusedUnanswerable != w.ru ||
			got.Invalid != w.invalid {
			t.Fatalf("split %d = %+v, want %+v", i, got, w)
		}
		if got.Answerable+got.Unanswerable+got.Invalid != got.Cases {
			t.Fatalf("%s denominators + invalid do not cover cases: %+v", got.Split, got)
		}
		if got.AnsweredAnswerable+got.RefusedAnswerable != got.Answerable {
			t.Fatalf("%s answerable cells do not partition denominator", got.Split)
		}
		if got.AnsweredUnanswerable+got.RefusedUnanswerable != got.Unanswerable {
			t.Fatalf("%s unanswerable cells do not partition denominator", got.Split)
		}
		cells := got.OrderedCells()
		if len(cells) != 4 {
			t.Fatalf("%s cell count = %d, want 4", got.Split, len(cells))
		}
		wantOrder := []string{"answered_answerable", "refused_answerable", "answered_unanswerable", "refused_unanswerable"}
		wantCounts := []int{w.aa, w.ra, w.au, w.ru}
		for j, key := range wantOrder {
			if cells[j].Cell != key {
				t.Fatalf("%s cell %d = %q, want %q", got.Split, j, cells[j].Cell, key)
			}
			if cells[j].Count != wantCounts[j] {
				t.Fatalf("%s cell %q count = %d, want %d", got.Split, key, cells[j].Count, wantCounts[j])
			}
			if got.Cells[j] != cells[j] {
				t.Fatalf("%s emitted cell %d = %+v, want %+v", got.Split, j, got.Cells[j], cells[j])
			}
		}
	}
	if len(report.Anomalies) != 0 {
		t.Fatalf("frozen snapshot anomalies = %v, want none", report.Anomalies)
	}

	dev, testSplit := report.Splits[0], report.Splits[1]
	overall := report.Splits[len(report.Splits)-1]
	if dev.Cases+testSplit.Cases != overall.Cases {
		t.Fatalf("split case totals do not conserve")
	}
	if dev.AnsweredAnswerable+testSplit.AnsweredAnswerable != overall.AnsweredAnswerable ||
		dev.RefusedAnswerable+testSplit.RefusedAnswerable != overall.RefusedAnswerable ||
		dev.AnsweredUnanswerable+testSplit.AnsweredUnanswerable != overall.AnsweredUnanswerable ||
		dev.RefusedUnanswerable+testSplit.RefusedUnanswerable != overall.RefusedUnanswerable {
		t.Fatalf("split cell totals do not conserve")
	}

	if report.Splits[0].Rates.AnswerableNonRefusalRate == nil ||
		*report.Splits[0].Rates.AnswerableNonRefusalRate != float64(132)/140 {
		t.Fatalf("dev answerable non-refusal rate = %v", report.Splits[0].Rates.AnswerableNonRefusalRate)
	}
	if report.Splits[0].Rates.UnanswerableRefusalRate == nil ||
		*report.Splits[0].Rates.UnanswerableRefusalRate != float64(2)/16 {
		t.Fatalf("dev unanswerable refusal rate = %v", report.Splits[0].Rates.UnanswerableRefusalRate)
	}
}

func TestRefusalReportContainsOnlyAggregates(t *testing.T) {
	snap := loadGateSnapshot(t)
	report, err := BuildRefusalReport(snap)
	if err != nil {
		t.Fatalf("build report: %v", err)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	text := string(raw)
	for _, forbidden := range []string{"testdata", "backend/", "/Users/", "/private/", "query", "answer_text"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("report leaked %q: %s", forbidden, text)
		}
	}
}

func TestRefusalReportJSONEmitsCanonicalOrderedCells(t *testing.T) {
	report, err := BuildRefusalReport(loadGateSnapshot(t))
	if err != nil {
		t.Fatalf("build report: %v", err)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	var decoded struct {
		Splits []struct {
			Split string `json:"split"`
			Cells []struct {
				Cell  string `json:"cell"`
				Count int    `json:"count"`
			} `json:"cells"`
		} `json:"splits"`
	}
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("decode report JSON: %v", err)
	}
	wantOrder := []string{"answered_answerable", "refused_answerable", "answered_unanswerable", "refused_unanswerable"}
	wantCounts := map[string][]int{
		"dev":     {132, 8, 14, 2},
		"test":    {36, 0, 4, 0},
		"overall": {168, 8, 18, 2},
	}
	if len(decoded.Splits) != 3 {
		t.Fatalf("splits = %d, want 3", len(decoded.Splits))
	}
	for _, split := range decoded.Splits {
		if len(split.Cells) != 4 {
			t.Fatalf("%s cells = %+v, want 4", split.Split, split.Cells)
		}
		for i, key := range wantOrder {
			if split.Cells[i].Cell != key {
				t.Fatalf("%s cell %d = %q, want %q", split.Split, i, split.Cells[i].Cell, key)
			}
			if split.Cells[i].Count != wantCounts[split.Split][i] {
				t.Fatalf("%s cell %q count = %d, want %d", split.Split, key, split.Cells[i].Count, wantCounts[split.Split][i])
			}
		}
	}
}

func synthReportSnapshot(cases ...PRGateCaseRow) *PRGateSnapshot {
	return &PRGateSnapshot{
		SnapshotVersion: 1,
		Kind:            "rag-pr-gate-snapshot",
		DatasetChecksum: "sha256:synthetic",
		SourceLabel:     "synthetic-test",
		Cases:           cases,
	}
}

func row(key, split, layer, status, kind string) PRGateCaseRow {
	return PRGateCaseRow{
		CaseKey:      key,
		Split:        split,
		Layer:        layer,
		AnswerStatus: status,
		AnswerKind:   kind,
	}
}

func countSplit(t *testing.T, report *RefusalReport, name string) RefusalSplitReport {
	t.Helper()
	for _, s := range report.Splits {
		if s.Split == name {
			return s
		}
	}
	t.Fatalf("split %q missing from report", name)
	return RefusalSplitReport{}
}

func TestRefusalReportUsesBothRefusalSignals(t *testing.T) {
	// Both refusal signals, each single-signal hit, and non-refusals on both
	// answerable and unanswerable layers, across mixed splits.
	snap := synthReportSnapshot(
		row("aa-both", "dev", "body_evidence", "no_evidence", "no_evidence"),
		row("aa-status", "dev", "body_evidence", "no_evidence", "grounded_content"),
		row("aa-kind", "dev", "body_evidence", "answered", "no_evidence"),
		row("aa-answered", "dev", "body_evidence", "answered", "grounded_content"),
		row("au-conv", "test", "no_answer", "answered", "conversational"),
		row("au-kind", "test", "no_answer", "answered", "no_evidence"),
		row("ru-status", "test", "no_answer", "no_evidence", "grounded_content"),
		row("ru-both", "test", "no_answer", "no_evidence", "no_evidence"),
	)
	report, err := BuildRefusalReport(snap)
	if err != nil {
		t.Fatalf("build report: %v", err)
	}

	dev := countSplit(t, report, "dev")
	if dev.AnsweredAnswerable != 1 || dev.RefusedAnswerable != 3 || dev.AnsweredUnanswerable != 0 || dev.RefusedUnanswerable != 0 {
		t.Fatalf("dev cells = %+v", dev)
	}
	if dev.Answerable != 4 || dev.Unanswerable != 0 {
		t.Fatalf("dev denominators = %d/%d", dev.Answerable, dev.Unanswerable)
	}
	testSplit := countSplit(t, report, "test")
	if testSplit.AnsweredAnswerable != 0 || testSplit.RefusedAnswerable != 0 || testSplit.AnsweredUnanswerable != 1 || testSplit.RefusedUnanswerable != 3 {
		t.Fatalf("test cells = %+v", testSplit)
	}
	if testSplit.Answerable != 0 || testSplit.Unanswerable != 4 {
		t.Fatalf("test denominators = %d/%d", testSplit.Answerable, testSplit.Unanswerable)
	}
	overall := countSplit(t, report, "overall")
	if overall.AnsweredAnswerable != 1 || overall.RefusedAnswerable != 3 || overall.AnsweredUnanswerable != 1 || overall.RefusedUnanswerable != 3 {
		t.Fatalf("overall cells = %+v", overall)
	}
	if overall.Cases != len(snap.Cases) {
		t.Fatalf("overall cases = %d, want %d", overall.Cases, len(snap.Cases))
	}
	for _, s := range report.Splits {
		if s.AnsweredAnswerable+s.RefusedAnswerable+s.AnsweredUnanswerable+s.RefusedUnanswerable+s.Invalid != s.Cases {
			t.Fatalf("%s cells + invalid != cases: %+v", s.Split, s)
		}
	}
	if len(report.Anomalies) != 0 {
		t.Fatalf("valid single-signal rows should not be anomalies: %v", report.Anomalies)
	}
}

func TestRefusalReportZeroDenominatorsAreNotComputable(t *testing.T) {
	// dev has only answerable rows; test has only unanswerable rows. Both
	// zero denominators must be flagged in split and (where applicable) overall.
	snap := synthReportSnapshot(
		row("dev-a", "dev", "body_evidence", "answered", "grounded_content"),
		row("test-u", "test", "no_answer", "answered", "grounded_content"),
	)
	report, err := BuildRefusalReport(snap)
	if err != nil {
		t.Fatalf("build report: %v", err)
	}
	dev := countSplit(t, report, "dev")
	if dev.Answerable != 1 || dev.Unanswerable != 0 {
		t.Fatalf("dev denominators = %d/%d", dev.Answerable, dev.Unanswerable)
	}
	if dev.Rates.UnanswerableNonRefusalRate != nil || dev.Rates.UnanswerableRefusalRate != nil {
		t.Fatalf("zero-denominator rates should be nil: %+v", dev.Rates)
	}
	if dev.Rates.AnswerableNonRefusalRate == nil || *dev.Rates.AnswerableNonRefusalRate != 1 {
		t.Fatalf("answerable non-refusal rate = %v", dev.Rates.AnswerableNonRefusalRate)
	}
	for _, key := range []string{"unanswerable_non_refusal_rate", "unanswerable_refusal_rate"} {
		if !refusalContains(dev.NotComputable, key) {
			t.Fatalf("dev not_computable %v missing %q", dev.NotComputable, key)
		}
	}
	testSplit := countSplit(t, report, "test")
	if testSplit.Rates.AnswerableNonRefusalRate != nil || testSplit.Rates.AnswerableRefusalRate != nil {
		t.Fatalf("zero-denominator rates should be nil: %+v", testSplit.Rates)
	}
	if len(testSplit.NotComputable) != 2 {
		t.Fatalf("test not_computable = %v, want 2 flags", testSplit.NotComputable)
	}
	overall := countSplit(t, report, "overall")
	if overall.Answerable != 1 || overall.Unanswerable != 1 {
		t.Fatalf("overall denominators = %d/%d", overall.Answerable, overall.Unanswerable)
	}
	if overall.Rates.AnswerableNonRefusalRate == nil || overall.Rates.UnanswerableNonRefusalRate == nil {
		t.Fatalf("overall rates should be computable: %+v", overall.Rates)
	}
	if len(overall.NotComputable) != 0 {
		t.Fatalf("overall not_computable = %v, want empty", overall.NotComputable)
	}
}

func TestRefusalReportIncludesAbsentSplitWithZeroDenominators(t *testing.T) {
	// A snapshot with only dev rows still reports test as zero, not omitted.
	report, err := BuildRefusalReport(synthReportSnapshot(
		row("dev-a", "dev", "body_evidence", "answered", "grounded_content"),
	))
	if err != nil {
		t.Fatalf("build report: %v", err)
	}
	if got := refusalSplitNames(report); len(got) != 3 || got[0] != "dev" || got[1] != "test" || got[2] != "overall" {
		t.Fatalf("split order = %v", got)
	}
	testSplit := countSplit(t, report, "test")
	if testSplit.Cases != 0 || len(testSplit.NotComputable) != 4 {
		t.Fatalf("absent test split = %+v", testSplit)
	}
}

func TestRefusalReportRejectsUnknownSplits(t *testing.T) {
	for _, split := range []string{"holdout", "alpha", "zeta", "overall", "DEV", "dev "} {
		t.Run(split, func(t *testing.T) {
			_, err := BuildRefusalReport(synthReportSnapshot(
				row("k", split, "body_evidence", "answered", "grounded_content"),
			))
			if err == nil {
				t.Fatalf("split %q should be rejected", split)
			}
			if !strings.Contains(err.Error(), "split") {
				t.Fatalf("error for split %q should mention split: %v", split, err)
			}
		})
	}
}

func TestRefusalReportRejectsBadInputExplicitly(t *testing.T) {
	validRow := row("k", "dev", "body_evidence", "answered", "grounded_content")

	cases := []struct {
		name string
		snap *PRGateSnapshot
	}{
		{"nil snapshot", nil},
		{"empty cases", synthReportSnapshot()},
		{"missing source label", func() *PRGateSnapshot { s := synthReportSnapshot(validRow); s.SourceLabel = ""; return s }()},
		{"missing checksum", func() *PRGateSnapshot { s := synthReportSnapshot(validRow); s.DatasetChecksum = ""; return s }()},
		{"duplicate case_key", synthReportSnapshot(validRow, validRow)},
		{"missing case_key", synthReportSnapshot(row("", "dev", "body_evidence", "answered", "grounded_content"))},
		{"missing split", synthReportSnapshot(row("k", "", "body_evidence", "answered", "grounded_content"))},
		{"missing layer", synthReportSnapshot(row("k", "dev", "", "answered", "grounded_content"))},
		{"missing answer_status", synthReportSnapshot(row("k", "dev", "body_evidence", "", "grounded_content"))},
		{"missing answer_kind", synthReportSnapshot(row("k", "dev", "body_evidence", "answered", ""))},
		{"reserved overall split row", synthReportSnapshot(row("k", "overall", "body_evidence", "answered", "grounded_content"))},
		{"unknown split row", synthReportSnapshot(row("k", "holdout", "body_evidence", "answered", "grounded_content"))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report, err := BuildRefusalReport(tc.snap)
			if err == nil {
				t.Fatalf("expected error, got report %+v", report)
			}
		})
	}
}

func TestRefusalReportUnknownStatesAreInvalidNotSuccess(t *testing.T) {
	snap := synthReportSnapshot(
		row("ok", "dev", "body_evidence", "answered", "grounded_content"),
		row("bad-status", "dev", "body_evidence", "mystery", "grounded_content"),
		row("bad-kind", "dev", "body_evidence", "answered", "mystery"),
		row("degraded", "test", "no_answer", "degraded", "grounded_content"),
		row("provider-error", "test", "no_answer", "provider_error", "grounded_content"),
	)
	report, err := BuildRefusalReport(snap)
	if err != nil {
		t.Fatalf("invalid row states should be reported as invalid, not fatal: %v", err)
	}
	dev := countSplit(t, report, "dev")
	if dev.Cases != 3 || dev.Invalid != 2 || dev.Answerable != 1 || dev.Unanswerable != 0 {
		t.Fatalf("dev = %+v", dev)
	}
	if dev.AnsweredAnswerable != 1 || dev.RefusedAnswerable != 0 {
		t.Fatalf("invalid rows leaked into success cell: %+v", dev)
	}
	testSplit := countSplit(t, report, "test")
	if testSplit.Cases != 2 || testSplit.Invalid != 2 || testSplit.Unanswerable != 0 || testSplit.AnsweredUnanswerable != 0 {
		t.Fatalf("non-final status leaked into unanswerable cells: %+v", testSplit)
	}
	overall := countSplit(t, report, "overall")
	if overall.Cases != 5 || overall.Answerable+overall.Unanswerable+overall.Invalid != overall.Cases {
		t.Fatalf("overall conservation broken: %+v", overall)
	}
	if overall.Invalid != 4 {
		t.Fatalf("overall invalid = %d, want 4", overall.Invalid)
	}
	if len(report.Anomalies) != 4 {
		t.Fatalf("anomalies = %v, want 4", report.Anomalies)
	}
	wantAnomalies := map[string]struct {
		field, value, reason string
	}{
		"bad-status":     {"answer_status", "<redacted>", "unknown answer_status"},
		"bad-kind":       {"answer_kind", "<redacted>", "unknown answer_kind"},
		"degraded":       {"answer_status", "degraded", "non-final answer_status"},
		"provider-error": {"answer_status", "provider_error", "non-final answer_status"},
	}
	for _, a := range report.Anomalies {
		if a.CaseKey == "" || a.Split == "" || a.Field == "" || a.Value == "" || a.Reason == "" {
			t.Fatalf("incomplete anomaly diagnostic: %+v", a)
		}
		want, ok := wantAnomalies[a.CaseKey]
		if !ok {
			t.Fatalf("unexpected anomaly: %+v", a)
		}
		if a.Field != want.field || a.Value != want.value || a.Reason != want.reason {
			t.Fatalf("anomaly %s = %+v, want field=%q value=%q reason=%q",
				a.CaseKey, a, want.field, want.value, want.reason)
		}
	}
}

func TestRefusalReportRedactsMalformedAnomalyValues(t *testing.T) {
	const (
		pathLike   = "/Users/alice/private/notes/answer_text"
		answerLike = "secret answer: the query terms and private context"
	)
	report, err := BuildRefusalReport(synthReportSnapshot(
		row("path-status", "dev", "body_evidence", pathLike, "grounded_content"),
		row("answer-kind", "dev", "body_evidence", "answered", answerLike),
	))
	if err != nil {
		t.Fatalf("build report: %v", err)
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	text := string(raw)
	for _, forbidden := range []string{pathLike, answerLike, "/Users/", "answer_text", "secret answer", "private context"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("report leaked malformed value %q: %s", forbidden, text)
		}
	}
	if len(report.Anomalies) != 2 {
		t.Fatalf("anomalies = %+v, want 2", report.Anomalies)
	}
	for _, a := range report.Anomalies {
		if a.Value != "<redacted>" {
			t.Fatalf("anomaly value = %q, want redacted", a.Value)
		}
	}
}

func refusalContains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func refusalSplitNames(report *RefusalReport) []string {
	out := make([]string, 0, len(report.Splits))
	for _, s := range report.Splits {
		out = append(out, s.Split)
	}
	return out
}
