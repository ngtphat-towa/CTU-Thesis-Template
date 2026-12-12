// Command coveragegate enforces minimum coverage from a Go coverprofile.
//
// Line coverage is statement coverage merged by block location across
// test binaries (the same merging `go tool cover` performs); block
// coverage is the share of blocks executed at least once.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type block struct {
	statements int
	count      int64
}

func main() {
	profile := flag.String("profile", "coverage.out", "path to coverprofile")
	minLine := flag.Float64("min-line", 80, "minimum statement coverage percent")
	minBlock := flag.Float64("min-block", 70, "minimum block coverage percent")
	flag.Parse()

	f, err := os.Open(*profile)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	merged := map[string]*block{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	first := true
	for sc.Scan() {
		line := sc.Text()
		if first { // mode: line
			first = false
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		loc := fields[0]
		n, err1 := strconv.Atoi(fields[1])
		c, err2 := strconv.ParseInt(fields[2], 10, 64)
		if err1 != nil || err2 != nil {
			continue
		}
		if b, ok := merged[loc]; ok {
			b.count += c
		} else {
			merged[loc] = &block{statements: n, count: c}
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	var totStmt, covStmt, totBlocks, covBlocks int
	for _, b := range merged {
		totStmt += b.statements
		totBlocks++
		if b.count > 0 {
			covStmt += b.statements
			covBlocks++
		}
	}
	linePct := pct(covStmt, totStmt)
	blockPct := pct(covBlocks, totBlocks)
	fmt.Printf("coverage gate: statements %.1f%% (min %.0f%%), blocks %.1f%% (min %.0f%%)\n",
		linePct, *minLine, blockPct, *minBlock)
	if linePct < *minLine || blockPct < *minBlock {
		fmt.Fprintln(os.Stderr, "coverage gate FAILED")
		os.Exit(1)
	}
	fmt.Println("coverage gate OK")
}

func pct(num, den int) float64 {
	if den == 0 {
		return 100
	}
	return 100 * float64(num) / float64(den)
}
