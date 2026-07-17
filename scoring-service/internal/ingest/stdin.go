// Package ingest abstracts where incoming transaction events come from, so
// the scoring service can run against stdin locally (piped from the
// generator) and against Event Hubs once deployed, without changing the
// scoring logic.
package ingest

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/HananProjects/fraudguard/scoring-service/internal/transaction"
)

// FromStdin reads newline-delimited JSON transactions from r and invokes
// handle for each one, until r is exhausted or ctx is cancelled. Blank lines
// are skipped; a malformed line is reported to stderr and skipped rather
// than aborting the whole stream, since one bad event shouldn't take down
// the service.
func FromStdin(ctx context.Context, r io.Reader, handle func(transaction.Transaction)) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var tx transaction.Transaction
		if err := json.Unmarshal(line, &tx); err != nil {
			fmt.Fprintf(os.Stderr, "ingest: skipping malformed line: %v\n", err)
			continue
		}
		handle(tx)
	}
	return scanner.Err()
}
