package sink

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/HananProjects/fraudguard/generator/internal/transaction"
)

// Stdout writes each transaction as a JSON line to the given writer. Used for
// local development and for piping into `az eventhubs eventhub send` or
// similar tooling before the real Event Hubs sink is wired in Phase 2.
type Stdout struct {
	w io.Writer
}

func NewStdout(w io.Writer) *Stdout {
	return &Stdout{w: w}
}

func (s *Stdout) Send(_ context.Context, tx transaction.Transaction) error {
	b, err := json.Marshal(tx)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(s.w, string(b))
	return err
}

func (s *Stdout) Close() error {
	return nil
}
