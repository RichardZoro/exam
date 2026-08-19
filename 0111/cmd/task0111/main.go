package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/RichardZoro/exam/0111/internal/data"
	"github.com/RichardZoro/exam/0111/internal/report"
	"github.com/RichardZoro/exam/0111/internal/stats"
)

func main() {
	var input string
	var outDir string
	flag.StringVar(&input, "input", "data/task5_tickets.json", "input ticket json file")
	flag.StringVar(&outDir, "out", "reports", "output directory")
	flag.Parse()

	tickets, err := data.LoadTickets(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load tickets: %v\n", err)
		os.Exit(1)
	}

	analysis := stats.Analyze(input, tickets)
	if err := report.Write(outDir, analysis); err != nil {
		fmt.Fprintf(os.Stderr, "write report: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("analyzed %d tickets\n", len(tickets))
	fmt.Printf("report written to %s\n", outDir)
	fmt.Printf("top anomaly count: %d\n", len(analysis.Anomalies))
}
