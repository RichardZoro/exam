package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/RichardZoro/exam/0112/internal/detector"
	"github.com/RichardZoro/exam/0112/internal/kb"
	"github.com/RichardZoro/exam/0112/internal/report"
	"github.com/RichardZoro/exam/0112/internal/rules"
)

func main() {
	input := flag.String("input", "data/task6_kb_articles.json", "knowledge base article JSON path")
	contextPath := flag.String("context", "docs/task6_business_context.md", "business context markdown path")
	outDir := flag.String("out", "reports", "output report directory")
	flag.Parse()

	if err := run(*input, *contextPath, *outDir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(input, contextPath, outDir string) error {
	articles, err := kb.LoadArticles(input)
	if err != nil {
		return err
	}
	contextText, err := kb.LoadContext(contextPath)
	if err != nil {
		return err
	}

	ruleSet := rules.Extract(contextText)
	result := detector.New(ruleSet).Scan(articles)

	if err := report.WriteAll(result, outDir); err != nil {
		return err
	}

	fmt.Printf("scanned_articles=%d\n", result.TotalArticles)
	fmt.Printf("problem_articles=%d\n", result.ProblemArticles)
	fmt.Printf("issues=%d\n", len(result.Issues))
	fmt.Printf("report_md=%s\n", filepath.Join(outDir, "report.md"))
	fmt.Printf("report_json=%s\n", filepath.Join(outDir, "report.json"))
	return nil
}
