package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/RichardZoro/exam/0110/internal/data"
	"github.com/RichardZoro/exam/0110/internal/detector"
	"github.com/RichardZoro/exam/0110/internal/eval"
	"github.com/RichardZoro/exam/0110/internal/report"
)

func main() {
	inputPath := flag.String("input", "data/task4_replies.json", "path to replies json")
	truthPath := flag.String("truth", "data/task4_ground_truth.json", "path to ground truth json")
	outDir := flag.String("out", "reports", "output directory")
	flag.Parse()

	replies, err := data.LoadReplies(*inputPath)
	must(err)
	truths, err := data.LoadGroundTruth(*truthPath)
	must(err)

	d := detector.New()
	analysis, err := eval.Evaluate(replies, truths, d)
	must(err)

	rep := report.BuildJSON(analysis)
	must(report.WriteJSON(filepath.Join(*outDir, "report.json"), rep))
	must(report.WriteMarkdown(filepath.Join(*outDir, "report.md"), report.BuildMarkdown(rep)))

	fmt.Printf("done: total=%d hallucination=%d fp=%d fn=%d precision=%.2f recall=%.2f f1=%.2f\n",
		analysis.Summary.Total,
		analysis.Summary.ActualPos,
		analysis.Summary.FalsePos,
		analysis.Summary.FalseNeg,
		analysis.Summary.Precision,
		analysis.Summary.Recall,
		analysis.Summary.F1,
	)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

