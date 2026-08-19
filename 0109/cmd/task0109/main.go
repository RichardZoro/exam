package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/RichardZoro/exam/0109/internal/data"
	"github.com/RichardZoro/exam/0109/internal/evaluator"
	"github.com/RichardZoro/exam/0109/internal/report"
)

func main() {
	inputPath := flag.String("input", "data/task3_auto_replies.json", "path to auto replies json")
	refsPath := flag.String("refs", "data/task3_human_ref.json", "path to human reference json")
	outDir := flag.String("out", "reports", "output directory for report.md and report.json")
	flag.Parse()

	autoRows, err := data.LoadAutoReplies(*inputPath)
	if err != nil {
		exitErr(err)
	}
	refRows, err := data.LoadHumanRefs(*refsPath)
	if err != nil {
		exitErr(err)
	}
	summary, err := evaluator.Evaluate(autoRows, refRows)
	if err != nil {
		exitErr(err)
	}
	if err := report.Write(*outDir, summary); err != nil {
		exitErr(err)
	}

	fmt.Printf("evaluated %d cases\n", summary.TotalCases)
	fmt.Printf("overall score: %.1f / 100 (%s)\n", summary.OverallScore, summary.QualityBand)
	fmt.Printf("human-note alignment: %d/%d (%.1f%%)\n", summary.HumanValidation.AlignedCases, summary.HumanValidation.ComparedCases, summary.HumanValidation.AlignmentRate)
	fmt.Printf("reports written: %s, %s\n", filepath.Join(*outDir, "report.md"), filepath.Join(*outDir, "report.json"))
	if len(summary.WorstCases) > 0 {
		fmt.Print("worst cases:")
		for _, item := range summary.WorstCases {
			fmt.Printf(" %s(%.1f)", item.ID, item.OverallScore)
		}
		fmt.Println()
	}
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
