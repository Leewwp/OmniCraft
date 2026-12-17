package main

import (
	"fmt"
	"io"
	"strings"

	rageval "omnicraft/backend/internal/service/rag_eval"
)

func writeRefusalReportHuman(w io.Writer, report *rageval.RefusalReport) {
	fmt.Fprintf(w, "Offline stratified refusal report — schema %s\n", report.SchemaVersion)
	fmt.Fprintf(w, "source: %s (%d cases)\n", report.Source.Label, report.Source.Cases)
	fmt.Fprintf(w, "checksum: %s\n", report.Source.DatasetChecksum)
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "status cells are turn-status proxies judged from answer_status/answer_kind")
	fmt.Fprintln(w, "(no_evidence refusal signal); they are not answer correctness, not factual hallucination, not production effect.")
	fmt.Fprintln(w, "legacy metric keys: correct_answer_rate = answerable_non_refusal_rate; hallucination_rate = unanswerable_non_refusal_rate")
	fmt.Fprintln(w, "")

	for _, s := range report.Splits {
		fmt.Fprintf(w, "split %s (cases %d, invalid %d)\n", s.Split, s.Cases, s.Invalid)
		fmt.Fprintf(w, "  answerable   %3d: answered_answerable %d  refused_answerable %d\n",
			s.Answerable, s.AnsweredAnswerable, s.RefusedAnswerable)
		fmt.Fprintf(w, "  unanswerable %3d: answered_unanswerable %d  refused_unanswerable %d\n",
			s.Unanswerable, s.AnsweredUnanswerable, s.RefusedUnanswerable)
		fmt.Fprintf(w, "  rates: answerable_non_refusal_rate %s  answerable_refusal_rate %s  unanswerable_non_refusal_rate %s  unanswerable_refusal_rate %s\n",
			formatRate(s.Rates.AnswerableNonRefusalRate),
			formatRate(s.Rates.AnswerableRefusalRate),
			formatRate(s.Rates.UnanswerableNonRefusalRate),
			formatRate(s.Rates.UnanswerableRefusalRate))
		notComputable := "none"
		if len(s.NotComputable) > 0 {
			notComputable = strings.Join(s.NotComputable, ", ")
		}
		fmt.Fprintf(w, "  not_computable: %s\n\n", notComputable)
	}

	fmt.Fprintf(w, "anomalies (%d):", len(report.Anomalies))
	if len(report.Anomalies) == 0 {
		fmt.Fprintln(w, " none")
		return
	}
	fmt.Fprintln(w, "")
	for _, a := range report.Anomalies {
		fmt.Fprintf(w, "  - case_key=%s split=%s field=%s value=%s reason=%s\n",
			a.CaseKey, a.Split, a.Field, a.Value, a.Reason)
	}
}

func formatRate(rate *float64) string {
	if rate == nil {
		return "n/a"
	}
	return fmt.Sprintf("%.4f", *rate)
}
