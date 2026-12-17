// Command rag-gate is the PR-level zero-cost evaluation gate (SP-22 E3, #562).
//
// It reads a frozen snapshot of golden labels plus recorded retrieval/answer
// outcomes (backend/testdata/rag_pr_gate_snapshot.jsonl) and asserts the
// derived retrieval-layer ID metrics and status-proxy refusal cells
// (answerable/unanswerable by answered/refused) against evals/thresholds.yaml.
// Those cells are turn-status proxies only: they are not answer correctness,
// factual hallucination, or production effect. It makes no provider calls,
// needs no database and finishes in milliseconds, so it is safe on every pull
// request.
//
// With -refusal-report it emits the opt-in offline stratified refusal report
// instead of evaluating thresholds.
//
// Exit codes: 0 = all assertions hold (or report generated with no invalid
// rows), 1 = at least one violation or invalid report row,
// 2 = usage or artifact error.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	rageval "omnicraft/backend/internal/service/rag_eval"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rag-gate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	snapshotPath := fs.String("snapshot", "testdata/rag_pr_gate_snapshot.jsonl", "frozen gate snapshot")
	thresholdsPath := fs.String("thresholds", "../evals/thresholds.yaml", "threshold contract")
	asJSON := fs.Bool("json", false, "emit machine-readable JSON (metrics/violations or refusal report)")
	verbose := fs.Bool("verbose", true, "print the human-readable metric/report table")
	refusalReport := fs.Bool("refusal-report", false, "emit the offline stratified refusal report (opt-in; does not evaluate gate thresholds)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	snap, err := rageval.LoadPRGateSnapshot(*snapshotPath)
	if err != nil {
		return fail(stderr, err)
	}
	if *refusalReport {
		report, err := rageval.BuildRefusalReport(snap)
		if err != nil {
			return fail(stderr, err)
		}
		if *asJSON {
			enc := json.NewEncoder(stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(report); err != nil {
				return fail(stderr, fmt.Errorf("encode json: %w", err))
			}
		} else if *verbose {
			writeRefusalReportHuman(stdout, report)
		}
		if len(report.Anomalies) > 0 {
			fmt.Fprintf(stderr, "FAIL: refusal report contains %d invalid row(s)\n", len(report.Anomalies))
			return 1
		}
		if !*asJSON {
			fmt.Fprintln(stdout, "\nPASS: refusal report generated (gate thresholds not evaluated)")
		}
		return 0
	}

	thresholds, err := rageval.LoadPRGateThresholds(*thresholdsPath)
	if err != nil {
		return fail(stderr, err)
	}

	metrics := rageval.ComputePRGateMetrics(snap)
	violations := rageval.EvaluatePRGate(metrics, thresholds)

	if *asJSON {
		out := map[string]any{
			"snapshot": map[string]any{
				"label":            snap.SourceLabel,
				"dataset_checksum": snap.DatasetChecksum,
				"cases":            len(snap.Cases),
			},
			"metrics":    metrics,
			"violations": violations,
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			return fail(stderr, fmt.Errorf("encode json: %w", err))
		}
	} else if *verbose {
		fmt.Fprintf(stdout, "PR eval gate — snapshot %q (%d cases, %s)\n\n",
			snap.SourceLabel, len(snap.Cases), shortChecksum(snap.DatasetChecksum))
		fmt.Fprintln(stdout, "retrieval layer (ID-based)")
		fmt.Fprintf(stdout, "  context recall @10 : %.4f  (evaluated %d, skipped %d)\n",
			metrics.ContextRecallAt10, metrics.RetrievalEvaluated, metrics.RetrievalNotEvaluated)
		fmt.Fprintf(stdout, "  hit rate @5 / @10  : %.4f / %.4f\n", metrics.HitRateAt5, metrics.HitRateAt10)
		fmt.Fprintf(stdout, "  mrr                : %.4f\n", metrics.MRR)
		fmt.Fprintln(stdout, "refusal status cells (turn-status proxy; not answer correctness, factual hallucination, or production effect)")
		fmt.Fprintf(stdout, "  answerable   %3d  answered %3d  refused %3d\n",
			metrics.Answerable, metrics.AnsweredAnswerable, metrics.RefusedAnswerable)
		fmt.Fprintf(stdout, "  unanswerable %3d  answered %3d  refused %3d\n",
			metrics.Unanswerable, metrics.AnsweredUnanswerable, metrics.RefusedUnanswerable)
		fmt.Fprintf(stdout, "  correct_answer_rate (answerable non-refusal)   %.4f  over_refusal_rate %.4f\n",
			metrics.CorrectAnswerRate, metrics.OverRefusalRate)
		fmt.Fprintf(stdout, "  hallucination_rate (unanswerable non-refusal)  %.4f  correct_refusal_rate %.4f\n",
			metrics.HallucinationRate, metrics.CorrectRefusalRate)
	}

	if len(violations) > 0 {
		fmt.Fprintf(stderr, "\nFAIL: %d threshold violation(s)\n", len(violations))
		for _, v := range violations {
			fmt.Fprintf(stderr, "  - %s [%s]\n", v.String(), v.Kind)
		}
		return 1
	}
	fmt.Fprintln(stdout, "\nPASS: all PR eval gate thresholds hold")
	return 0
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "rag-gate: %v\n", err)
	return 2
}

func shortChecksum(sum string) string {
	if len(sum) > 24 {
		return sum[:24] + "…"
	}
	return sum
}
