package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	rageval "omnicraft/backend/internal/service/rag_eval"
)

const (
	testSnapshotPath   = "../../testdata/rag_pr_gate_snapshot.jsonl"
	testThresholdsPath = "../../../evals/thresholds.yaml"
)

func TestRunLegacyJSONCompatibility(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{
		"-json",
		"-snapshot", testSnapshotPath,
		"-thresholds", testThresholdsPath,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}

	raw := stdout.Bytes()
	dec := json.NewDecoder(bytes.NewReader(raw))
	var out map[string]any
	if err := dec.Decode(&out); err != nil {
		t.Fatalf("decode legacy JSON: %v\nstdout: %s", err, stdout.String())
	}
	// The legacy JSON mode prints the PASS marker after the JSON object, which
	// the shipped compatibility contract keeps unchanged.
	if !bytes.Contains(raw, []byte("PASS: all PR eval gate thresholds hold")) {
		t.Fatalf("legacy PASS marker missing; stdout = %s", raw)
	}

	topKeys := mapKeys(out)
	wantTop := map[string]bool{"snapshot": true, "metrics": true, "violations": true}
	if !equalKeySet(topKeys, wantTop) {
		t.Fatalf("legacy top-level keys changed: got %v, want %v", topKeys, wantTop)
	}
	snapshot, ok := out["snapshot"].(map[string]any)
	if !ok {
		t.Fatalf("snapshot is not an object: %T", out["snapshot"])
	}
	snapKeys := mapKeys(snapshot)
	wantSnap := map[string]bool{"label": true, "dataset_checksum": true, "cases": true}
	if !equalKeySet(snapKeys, wantSnap) {
		t.Fatalf("legacy snapshot keys changed: got %v, want %v", snapKeys, wantSnap)
	}
	if snapshot["label"] != "sp22-e1-baseline-dev" {
		t.Fatalf("snapshot label = %v", snapshot["label"])
	}
	if snapshot["cases"].(float64) != 196 {
		t.Fatalf("snapshot cases = %v, want 196", snapshot["cases"])
	}
	metrics, ok := out["metrics"].(map[string]any)
	if !ok {
		t.Fatalf("metrics is not an object: %T", out["metrics"])
	}
	wantMetrics := map[string]bool{
		"cases": true, "answerable": true, "unanswerable": true,
		"context_recall_at_10": true, "hit_rate_at_5": true, "hit_rate_at_10": true,
		"mrr": true, "correct_answer_rate": true, "over_refusal_rate": true,
		"hallucination_rate": true, "correct_refusal_rate": true,
		"answered_answerable": true, "refused_answerable": true,
		"answered_unanswerable": true, "refused_unanswerable": true,
		"retrieval_evaluated": true, "retrieval_not_evaluated": true,
	}
	if !equalKeySet(mapKeys(metrics), wantMetrics) {
		t.Fatalf("legacy metric keys changed: got %v, want %v", mapKeys(metrics), wantMetrics)
	}
	// EvaluatePRGate returns a nil slice when there are no violations, which
	// the legacy JSON contract encodes as null.
	if v, present := out["violations"]; !present || v != nil {
		t.Fatalf("legacy violations = %#v, want present null", v)
	}
}

func mapKeys(m map[string]any) map[string]bool {
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}

func equalKeySet(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k := range a {
		if !b[k] {
			return false
		}
	}
	return true
}

func absPath(t *testing.T, rel string) string {
	t.Helper()
	p, err := filepath.Abs(rel)
	if err != nil {
		t.Fatalf("abs %q: %v", rel, err)
	}
	return p
}

func TestRunRefusalReportHumanOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{
		"-refusal-report",
		"-snapshot", testSnapshotPath,
		// Report mode must not require or evaluate thresholds.
		"-thresholds", filepath.Join(t.TempDir(), "missing-thresholds.yaml"),
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"rag-refusal-report-v1",
		"sp22-e1-baseline-dev",
		"sha256:e98c09112f87cec9f3b4f93fa67a70de23e4d3d05d3e0defa82c36198f785814",
		"split dev (cases 156, invalid 0)",
		"split test (cases 40, invalid 0)",
		"split overall (cases 196, invalid 0)",
		"answerable   140: answered_answerable 132  refused_answerable 8",
		"unanswerable  16: answered_unanswerable 14  refused_unanswerable 2",
		"answerable_non_refusal_rate 0.9429",
		"unanswerable_non_refusal_rate 0.8750",
		"correct_answer_rate = answerable_non_refusal_rate",
		"hallucination_rate = unanswerable_non_refusal_rate",
		"not answer correctness",
		"not factual hallucination",
		"PASS: refusal report generated",
		"anomalies (0): none",
	} {
		if !bytes.Contains([]byte(out), []byte(want)) {
			t.Fatalf("human report missing %q\noutput:\n%s", want, out)
		}
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
	for _, forbidden := range []string{"answerable accuracy", "refusal accuracy", "testdata", "/private/"} {
		if bytes.Contains([]byte(out), []byte(forbidden)) {
			t.Fatalf("human report leaked/used outdated %q:\n%s", forbidden, out)
		}
	}
}

func TestRunRefusalReportJSONOutput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{
		"-refusal-report",
		"-json",
		"-snapshot", absPath(t, testSnapshotPath),
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	raw := stdout.String()
	if bytes.Contains([]byte(raw), []byte("PASS")) {
		t.Fatalf("JSON report mode must not append a human success marker:\n%s", raw)
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(raw)))
	var report struct {
		SchemaVersion string `json:"schema_version"`
		Source        struct {
			Label           string `json:"source_label"`
			DatasetChecksum string `json:"dataset_checksum"`
			Cases           int    `json:"cases"`
		} `json:"source"`
		Splits []struct {
			Split                string                     `json:"split"`
			Cases                int                        `json:"cases"`
			Invalid              int                        `json:"invalid"`
			Answerable           int                        `json:"answerable"`
			Unanswerable         int                        `json:"unanswerable"`
			AnsweredAnswerable   int                        `json:"answered_answerable"`
			RefusedAnswerable    int                        `json:"refused_answerable"`
			AnsweredUnanswerable int                        `json:"answered_unanswerable"`
			RefusedUnanswerable  int                        `json:"refused_unanswerable"`
			Cells                []rageval.RefusalCellCount `json:"cells"`
			Rates                map[string]*float64        `json:"rates"`
			NotComputable        []string                   `json:"not_computable"`
		} `json:"splits"`
		Anomalies []any `json:"anomalies"`
	}
	if err := dec.Decode(&report); err != nil {
		t.Fatalf("decode report JSON: %v\nstdout: %s", err, raw)
	}
	if dec.More() {
		t.Fatalf("JSON report mode emitted extra values after the report")
	}
	if report.SchemaVersion != "rag-refusal-report-v1" {
		t.Fatalf("schema_version = %q", report.SchemaVersion)
	}
	if report.Source.Label != "sp22-e1-baseline-dev" ||
		report.Source.DatasetChecksum != "sha256:e98c09112f87cec9f3b4f93fa67a70de23e4d3d05d3e0defa82c36198f785814" ||
		report.Source.Cases != 196 {
		t.Fatalf("source = %+v", report.Source)
	}
	if len(report.Splits) != 3 {
		t.Fatalf("splits = %d, want 3", len(report.Splits))
	}
	wantSplits := []struct {
		name                     string
		cases, answerable, unans int
		aa, ra, au, ru           int
	}{
		{"dev", 156, 140, 16, 132, 8, 14, 2},
		{"test", 40, 36, 4, 36, 0, 4, 0},
		{"overall", 196, 176, 20, 168, 8, 18, 2},
	}
	for i, w := range wantSplits {
		got := report.Splits[i]
		if got.Split != w.name || got.Cases != w.cases || got.Invalid != 0 ||
			got.Answerable != w.answerable || got.Unanswerable != w.unans ||
			got.AnsweredAnswerable != w.aa || got.RefusedAnswerable != w.ra ||
			got.AnsweredUnanswerable != w.au || got.RefusedUnanswerable != w.ru {
			t.Fatalf("split %d = %+v, want %+v", i, got, w)
		}
		if got.Rates["answerable_non_refusal_rate"] == nil ||
			got.Rates["unanswerable_non_refusal_rate"] == nil {
			t.Fatalf("split %s rates = %v", got.Split, got.Rates)
		}
		wantCells := []rageval.RefusalCellCount{
			{Cell: "answered_answerable", Count: w.aa},
			{Cell: "refused_answerable", Count: w.ra},
			{Cell: "answered_unanswerable", Count: w.au},
			{Cell: "refused_unanswerable", Count: w.ru},
		}
		if len(got.Cells) != len(wantCells) {
			t.Fatalf("split %s cells = %+v, want %+v", got.Split, got.Cells, wantCells)
		}
		for j := range wantCells {
			if got.Cells[j] != wantCells[j] {
				t.Fatalf("split %s cell %d = %+v, want %+v", got.Split, j, got.Cells[j], wantCells[j])
			}
		}
	}
	if report.Anomalies == nil || len(report.Anomalies) != 0 {
		t.Fatalf("anomalies = %#v, want empty array", report.Anomalies)
	}
	for _, forbidden := range []string{absPath(t, testSnapshotPath), "testdata", "/private/", "answer_text"} {
		if bytes.Contains([]byte(raw), []byte(forbidden)) {
			t.Fatalf("JSON report leaked %q:\n%s", forbidden, raw)
		}
	}
}

func writeTempSnapshot(t *testing.T, snap rageval.PRGateSnapshot) string {
	t.Helper()
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("marshal snapshot: %v", err)
	}
	path := filepath.Join(t.TempDir(), "snapshot.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}
	return path
}

func validRowForCLI(key, split, layer, status, kind string) rageval.PRGateCaseRow {
	return rageval.PRGateCaseRow{
		CaseKey: key, Split: split, Layer: layer,
		AnswerStatus: status, AnswerKind: kind,
	}
}

func TestRunRefusalReportInvalidInputExitsNonZeroWithoutSuccessMarker(t *testing.T) {
	dup := validRowForCLI("dup-key", "dev", "body_evidence", "answered", "grounded_content")
	dupPath := writeTempSnapshot(t, rageval.PRGateSnapshot{
		SnapshotVersion: 1,
		Kind:            "rag-pr-gate-snapshot",
		DatasetChecksum: "sha256:synthetic",
		SourceLabel:     "synthetic-test",
		Cases:           []rageval.PRGateCaseRow{dup, dup},
	})
	unknownSplitPath := writeTempSnapshot(t, rageval.PRGateSnapshot{
		SnapshotVersion: 1,
		Kind:            "rag-pr-gate-snapshot",
		DatasetChecksum: "sha256:synthetic",
		SourceLabel:     "synthetic-test",
		Cases: []rageval.PRGateCaseRow{
			validRowForCLI("holdout", "holdout", "body_evidence", "answered", "grounded_content"),
		},
	})

	for _, tc := range []struct {
		name string
		args []string
	}{
		{"human", []string{"-refusal-report", "-snapshot", dupPath}},
		{"json", []string{"-refusal-report", "-json", "-snapshot", dupPath}},
		{"unknown split human", []string{"-refusal-report", "-snapshot", unknownSplitPath}},
		{"unknown split json", []string{"-refusal-report", "-json", "-snapshot", unknownSplitPath}},
		{"missing file", []string{"-refusal-report", "-snapshot", filepath.Join(t.TempDir(), "absent.json")}},
		{"unknown flag", []string{"-refusal-report", "-no-such-flag"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := run(tc.args, &stdout, &stderr)
			if code == 0 {
				t.Fatalf("exit code = 0, want non-zero; stdout = %s", stdout.String())
			}
			if bytes.Contains(stdout.Bytes(), []byte("PASS")) {
				t.Fatalf("invalid input printed success marker:\n%s", stdout.String())
			}
			if stdout.Len() != 0 {
				t.Fatalf("failed mode wrote stdout: %q", stdout.String())
			}
			if stderr.Len() == 0 {
				t.Fatalf("expected diagnostic on stderr")
			}
		})
	}
}

func TestRunRefusalReportDiagnosticsAndZeroDenominators(t *testing.T) {
	snapPath := writeTempSnapshot(t, rageval.PRGateSnapshot{
		SnapshotVersion: 1,
		Kind:            "rag-pr-gate-snapshot",
		DatasetChecksum: "sha256:synthetic",
		SourceLabel:     "synthetic-test",
		Cases: []rageval.PRGateCaseRow{
			validRowForCLI("ok-dev", "dev", "body_evidence", "answered", "grounded_content"),
			validRowForCLI("bad-status", "dev", "body_evidence", "mystery", "grounded_content"),
			validRowForCLI("bad-kind", "test", "no_answer", "answered", "mystery"),
		},
	})

	var stdout, stderr bytes.Buffer
	code := run([]string{"-refusal-report", "-snapshot", snapPath}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("human diagnostics exit code = %d, want 1; stderr = %s", code, stderr.String())
	}
	out := stdout.String()
	if bytes.Contains([]byte(out), []byte("PASS")) {
		t.Fatalf("invalid rows must not print a success marker:\n%s", out)
	}
	if !bytes.Contains(stderr.Bytes(), []byte("invalid row")) {
		t.Fatalf("invalid rows missing failure diagnostic: %s", stderr.String())
	}
	for _, want := range []string{
		"split dev (cases 2, invalid 1)",
		"answered_answerable 1  refused_answerable 0",
		"split test (cases 1, invalid 1)",
		"not_computable: unanswerable_non_refusal_rate, unanswerable_refusal_rate",
		"unanswerable_non_refusal_rate n/a",
		"anomalies (2):",
		"case_key=bad-status split=dev field=answer_status value=<redacted> reason=unknown answer_status",
		"case_key=bad-kind split=test field=answer_kind value=<redacted> reason=unknown answer_kind",
	} {
		if !bytes.Contains([]byte(out), []byte(want)) {
			t.Fatalf("diagnostics output missing %q\noutput:\n%s", want, out)
		}
	}

	var jsonOut, jsonErr bytes.Buffer
	code = run([]string{"-refusal-report", "-json", "-snapshot", snapPath}, &jsonOut, &jsonErr)
	if code != 1 {
		t.Fatalf("json diagnostics exit code = %d, want 1; stderr = %s", code, jsonErr.String())
	}
	if bytes.Contains(jsonOut.Bytes(), []byte("PASS")) {
		t.Fatalf("json diagnostics must not include a success marker: %s", jsonOut.String())
	}
	var report struct {
		Splits []struct {
			Split                string                     `json:"split"`
			Invalid              int                        `json:"invalid"`
			AnsweredAnswerable   int                        `json:"answered_answerable"`
			RefusedAnswerable    int                        `json:"refused_answerable"`
			AnsweredUnanswerable int                        `json:"answered_unanswerable"`
			RefusedUnanswerable  int                        `json:"refused_unanswerable"`
			Cells                []rageval.RefusalCellCount `json:"cells"`
			Rates                map[string]*float64        `json:"rates"`
			NotComputable        []string                   `json:"not_computable"`
		} `json:"splits"`
		Anomalies []rageval.RefusalAnomaly `json:"anomalies"`
	}
	if err := json.Unmarshal(jsonOut.Bytes(), &report); err != nil {
		t.Fatalf("decode diagnostics JSON: %v\nstdout: %s", err, jsonOut.String())
	}
	if len(report.Splits) != 3 || report.Splits[0].Split != "dev" || report.Splits[1].Split != "test" || report.Splits[2].Split != "overall" {
		t.Fatalf("splits = %+v", report.Splits)
	}
	if report.Splits[0].Invalid != 1 || report.Splits[1].Invalid != 1 || report.Splits[2].Invalid != 2 {
		t.Fatalf("invalid counts = %+v", report.Splits)
	}
	if report.Splits[0].AnsweredAnswerable != 1 || report.Splits[0].AnsweredUnanswerable != 0 {
		t.Fatalf("unknown states leaked into dev cells: %+v", report.Splits[0])
	}
	if report.Splits[0].Rates["unanswerable_non_refusal_rate"] != nil {
		t.Fatalf("zero-denominator rate should be null: %v", report.Splits[0].Rates)
	}
	if len(report.Splits[0].NotComputable) != 2 || report.Splits[0].NotComputable[0] != "unanswerable_non_refusal_rate" {
		t.Fatalf("not_computable = %v", report.Splits[0].NotComputable)
	}
	if len(report.Anomalies) != 2 {
		t.Fatalf("anomalies = %+v, want 2", report.Anomalies)
	}
	if report.Anomalies[0].CaseKey != "bad-status" || report.Anomalies[1].CaseKey != "bad-kind" {
		t.Fatalf("anomaly order/content = %+v", report.Anomalies)
	}
}

func TestRunRefusalReportDoesNotEchoMalformedValues(t *testing.T) {
	const (
		pathLike   = "/Users/alice/private/notes/answer_text"
		answerLike = "secret answer: the query terms and private context"
	)
	snapPath := writeTempSnapshot(t, rageval.PRGateSnapshot{
		SnapshotVersion: 1,
		Kind:            "rag-pr-gate-snapshot",
		DatasetChecksum: "sha256:synthetic",
		SourceLabel:     "synthetic-test",
		Cases: []rageval.PRGateCaseRow{
			validRowForCLI("path-status", "dev", "body_evidence", pathLike, "grounded_content"),
			validRowForCLI("answer-kind", "dev", "body_evidence", "answered", answerLike),
		},
	})
	for _, args := range [][]string{
		{"-refusal-report", "-snapshot", snapPath},
		{"-refusal-report", "-json", "-snapshot", snapPath},
	} {
		var stdout, stderr bytes.Buffer
		code := run(args, &stdout, &stderr)
		if code != 1 {
			t.Fatalf("args %v exit code = %d, want 1; stderr = %s", args, code, stderr.String())
		}
		combined := stdout.String() + stderr.String()
		for _, forbidden := range []string{pathLike, answerLike, "/Users/", "answer_text", "secret answer", "private context"} {
			if bytes.Contains([]byte(combined), []byte(forbidden)) {
				t.Fatalf("args %v leaked malformed value %q:\n%s", args, forbidden, combined)
			}
		}
		isJSON := false
		for _, arg := range args {
			if arg == "-json" {
				isJSON = true
			}
		}
		if isJSON {
			var report struct {
				Anomalies []rageval.RefusalAnomaly `json:"anomalies"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &report); err != nil {
				t.Fatalf("decode json report: %v", err)
			}
			if len(report.Anomalies) != 2 {
				t.Fatalf("json anomalies = %+v, want 2", report.Anomalies)
			}
			for _, a := range report.Anomalies {
				if a.Value != "<redacted>" {
					t.Fatalf("json anomaly value = %q, want redacted", a.Value)
				}
			}
		} else if !bytes.Contains(stdout.Bytes(), []byte("value=<redacted>")) {
			t.Fatalf("human output missing redacted marker:\n%s", stdout.String())
		}
		if bytes.Contains(stdout.Bytes(), []byte("PASS")) {
			t.Fatalf("args %v printed success marker with invalid rows:\n%s", args, stdout.String())
		}
	}
}

func TestRunRefusalReportHonorsVerboseFlag(t *testing.T) {
	// Human mode: the report table is verbose-only, but the success marker
	// matches the legacy flag contract.
	var stdout, stderr bytes.Buffer
	code := run([]string{"-refusal-report", "-verbose=false", "-snapshot", testSnapshotPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	out := stdout.String()
	if bytes.Contains([]byte(out), []byte("Offline stratified refusal report")) ||
		bytes.Contains([]byte(out), []byte("split dev")) {
		t.Fatalf("-verbose=false should suppress the human table:\n%s", out)
	}
	if !bytes.Contains([]byte(out), []byte("PASS: refusal report generated")) {
		t.Fatalf("-verbose=false success marker missing:\n%s", out)
	}
	if stderr.Len() != 0 {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}

	// JSON mode stays machine-readable regardless of -verbose.
	var jsonOut, jsonErr bytes.Buffer
	code = run([]string{"-refusal-report", "-json", "-verbose=false", "-snapshot", testSnapshotPath}, &jsonOut, &jsonErr)
	if code != 0 {
		t.Fatalf("json exit code = %d, stderr = %s", code, jsonErr.String())
	}
	if bytes.Contains(jsonOut.Bytes(), []byte("PASS")) || bytes.Contains(jsonOut.Bytes(), []byte("Offline stratified refusal report")) {
		t.Fatalf("json mode mixed human output with -verbose=false:\n%s", jsonOut.String())
	}
	var decoded struct {
		SchemaVersion string            `json:"schema_version"`
		Splits        []json.RawMessage `json:"splits"`
	}
	if err := json.Unmarshal(jsonOut.Bytes(), &decoded); err != nil {
		t.Fatalf("decode json with -verbose=false: %v", err)
	}
	if decoded.SchemaVersion != "rag-refusal-report-v1" || len(decoded.Splits) != 3 {
		t.Fatalf("decoded json = %+v", decoded)
	}

	// Invalid rows still fail non-zero without a success marker.
	badPath := writeTempSnapshot(t, rageval.PRGateSnapshot{
		SnapshotVersion: 1,
		Kind:            "rag-pr-gate-snapshot",
		DatasetChecksum: "sha256:synthetic",
		SourceLabel:     "synthetic-test",
		Cases: []rageval.PRGateCaseRow{
			validRowForCLI("bad-status", "dev", "body_evidence", "mystery", "grounded_content"),
		},
	})
	var badOut, badErr bytes.Buffer
	code = run([]string{"-refusal-report", "-verbose=false", "-snapshot", badPath}, &badOut, &badErr)
	if code != 1 {
		t.Fatalf("invalid rows exit code = %d, want 1; stderr = %s", code, badErr.String())
	}
	if bytes.Contains(badOut.Bytes(), []byte("PASS")) || bytes.Contains(badOut.Bytes(), []byte("split dev")) {
		t.Fatalf("invalid rows with -verbose=false wrote unexpected stdout:\n%s", badOut.String())
	}
	if !bytes.Contains(badErr.Bytes(), []byte("FAIL: refusal report contains 1 invalid row(s)")) {
		t.Fatalf("invalid rows missing failure diagnostic: %s", badErr.String())
	}
}

func TestRunLegacyFailureSemanticsUnchanged(t *testing.T) {
	thresholdPath := filepath.Join(t.TempDir(), "thresholds.yaml")
	thresholds := `artifact_version: 1
minimums:
  context_recall_at_10: 1.0
maximums:
  over_refusal_rate: 0.0
integrity:
  min_cases: 1
`
	if err := os.WriteFile(thresholdPath, []byte(thresholds), 0o600); err != nil {
		t.Fatalf("write thresholds: %v", err)
	}

	var stdout, stderr bytes.Buffer
	code := run([]string{
		"-snapshot", testSnapshotPath,
		"-thresholds", thresholdPath,
	}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("threshold violation exit code = %d, want 1; stderr = %s", code, stderr.String())
	}
	if bytes.Contains(stdout.Bytes(), []byte("PASS")) {
		t.Fatalf("failed gate printed PASS marker: %s", stdout.String())
	}
	if !bytes.Contains(stderr.Bytes(), []byte("FAIL:")) {
		t.Fatalf("threshold failure missing FAIL diagnostic: %s", stderr.String())
	}

	var jsonErr bytes.Buffer
	var jsonStdout bytes.Buffer
	code = run([]string{
		"-json",
		"-snapshot", testSnapshotPath,
		"-thresholds", thresholdPath,
	}, &jsonStdout, &jsonErr)
	if code != 1 {
		t.Fatalf("legacy JSON failure exit code = %d, want 1", code)
	}
	var out map[string]any
	if err := json.NewDecoder(bytes.NewReader(jsonStdout.Bytes())).Decode(&out); err != nil {
		t.Fatalf("decode failing legacy JSON: %v\nstdout: %s", err, jsonStdout.String())
	}
	violations, ok := out["violations"].([]any)
	if !ok || len(violations) != 2 {
		t.Fatalf("legacy JSON violations = %#v, want 2 entries", out["violations"])
	}

	var badOut, badErr bytes.Buffer
	code = run([]string{"-snapshot", "does-not-exist.jsonl"}, &badOut, &badErr)
	if code != 2 {
		t.Fatalf("missing snapshot exit code = %d, want 2", code)
	}
	if bytes.Contains(badOut.Bytes(), []byte("PASS")) || badErr.Len() == 0 {
		t.Fatalf("invalid legacy snapshot output = %q / stderr %q", badOut.String(), badErr.String())
	}
}

func TestRunLegacyHumanOutputUsesStatusProxyWording(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{
		"-snapshot", testSnapshotPath,
		"-thresholds", testThresholdsPath,
	}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"refusal status cells (turn-status proxy; not answer correctness, factual hallucination, or production effect)",
		"correct_answer_rate (answerable non-refusal)",
		"over_refusal_rate",
		"hallucination_rate (unanswerable non-refusal)",
		"correct_refusal_rate",
		"0.9545",
		"0.9000",
		"PASS: all PR eval gate thresholds hold",
	} {
		if !bytes.Contains([]byte(out), []byte(want)) {
			t.Fatalf("legacy human output missing %q\noutput:\n%s", want, out)
		}
	}
	for _, forbidden := range []string{"answerable accuracy", "refusal accuracy", "correct answer ", "hallucination  "} {
		if bytes.Contains([]byte(out), []byte(forbidden)) {
			t.Fatalf("legacy human output still uses outdated wording %q:\n%s", forbidden, out)
		}
	}
}

func TestRunRefusalReportZeroDenominatorsStayValidAndExitZero(t *testing.T) {
	snapPath := writeTempSnapshot(t, rageval.PRGateSnapshot{
		SnapshotVersion: 1,
		Kind:            "rag-pr-gate-snapshot",
		DatasetChecksum: "sha256:synthetic",
		SourceLabel:     "synthetic-dev-only",
		Cases: []rageval.PRGateCaseRow{
			validRowForCLI("dev-only", "dev", "body_evidence", "answered", "grounded_content"),
		},
	})
	var stdout, stderr bytes.Buffer
	code := run([]string{"-refusal-report", "-snapshot", snapPath}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %s", code, stderr.String())
	}
	out := stdout.String()
	for _, want := range []string{
		"split test (cases 0, invalid 0)",
		"not_computable: answerable_non_refusal_rate, answerable_refusal_rate, unanswerable_non_refusal_rate, unanswerable_refusal_rate",
		"answerable_non_refusal_rate n/a",
		"anomalies (0): none",
		"PASS: refusal report generated",
	} {
		if !bytes.Contains([]byte(out), []byte(want)) {
			t.Fatalf("zero-denominator output missing %q\noutput:\n%s", want, out)
		}
	}
}
