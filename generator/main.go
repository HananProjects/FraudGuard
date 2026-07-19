// Command generator produces synthetic transaction events for FraudGuard,
// optionally injecting known fraud patterns so the scoring service's
// detection accuracy can be exercised and measured.
package main

import (
	"context"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/HananProjects/fraudguard/generator/internal/inject"
	"github.com/HananProjects/fraudguard/generator/internal/sink"
	"github.com/HananProjects/fraudguard/generator/internal/transaction"
)

// homeCities seeds account home locations. A handful of cities, each with
// many accounts jittered around it, is more realistic than one account per
// city: it keeps per-account transaction cadence low even at a healthy
// aggregate event rate, which is what the velocity/geo-velocity checks
// assume ("many accounts share the stream", not "five accounts take turns").
var homeCities = []struct {
	name string
	lat  float64
	long float64
}{
	{"Saskatoon", 52.1332, -106.6700},
	{"Toronto", 43.6532, -79.3832},
	{"Vancouver", 49.2827, -123.1207},
	{"Calgary", 51.0447, -114.0719},
	{"Montreal", 45.5019, -73.5674},
	{"Ottawa", 45.4215, -75.6972},
	{"Winnipeg", 49.8951, -97.1384},
	{"Halifax", 44.6488, -63.5752},
}

// defaultAccounts generates n accounts distributed across homeCities, each
// with its own home location jittered slightly off its city center.
func defaultAccounts(seed int64, n int) []inject.Account {
	rng := rand.New(rand.NewSource(seed))
	accounts := make([]inject.Account, 0, n)
	for i := 0; i < n; i++ {
		city := homeCities[rng.Intn(len(homeCities))]
		accounts = append(accounts, inject.Account{
			ID:       fmt.Sprintf("acct-%04d", 1000+i),
			HomeLat:  city.lat + (rng.Float64()-0.5)*0.2,
			HomeLong: city.long + (rng.Float64()-0.5)*0.2,
		})
	}
	return accounts
}

// anomalyInjectionRate is the fraction of ticks that inject an anomaly in
// "random" mode, approximating a realistic mostly-normal traffic mix.
const anomalyInjectionRate = 0.05

func main() {
	mode := flag.String("mode", "normal", "normal | amount | velocity | geo | random")
	rate := flag.Float64("rate", 1.0, "ticks per second (each tick emits one event, or a burst for velocity/geo)")
	count := flag.Int("count", 0, "number of ticks to emit before exiting (0 = run until interrupted)")
	seed := flag.Int64("seed", time.Now().UnixNano(), "RNG seed, for reproducible runs")
	numAccounts := flag.Int("accounts", 200, "size of the simulated account pool - keep well above rate*VelocityWindow so normal traffic doesn't look like a burst")
	sinkKind := flag.String("sink", "stdout", "stdout | eventhub (eventhub reads EVENTHUB_CONNECTION_STRING and EVENTHUB_NAME from the environment)")
	flag.Parse()

	g := inject.New(*seed, defaultAccounts(*seed, *numAccounts))
	rng := rand.New(rand.NewSource(*seed))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	s, err := newSink(ctx, *sinkKind)
	if err != nil {
		fmt.Fprintf(os.Stderr, "generator: %v\n", err)
		os.Exit(1)
	}
	defer s.Close()

	fmt.Fprintf(os.Stderr, "generator: mode=%s rate=%.2f/s count=%d seed=%d\n", *mode, *rate, *count, *seed)

	ticker := time.NewTicker(time.Duration(float64(time.Second) / *rate))
	defer ticker.Stop()

	ticks := 0
	for *count == 0 || ticks < *count {
		select {
		case <-ctx.Done():
			fmt.Fprintln(os.Stderr, "generator: interrupted, shutting down")
			return
		case <-ticker.C:
			batch, err := nextBatch(*mode, g, rng)
			if err != nil {
				fmt.Fprintf(os.Stderr, "generator: %v\n", err)
				return
			}
			for _, tx := range batch {
				if err := s.Send(ctx, tx); err != nil {
					fmt.Fprintf(os.Stderr, "generator: send failed: %v\n", err)
				}
			}
			ticks++
		}
	}
}

// newSink builds the configured Sink. "eventhub" requires
// EVENTHUB_CONNECTION_STRING and EVENTHUB_NAME in the environment - these are
// the exact names Terraform's container_app module injects, so no additional
// mapping is needed when this binary runs as the deployed generator job.
func newSink(ctx context.Context, kind string) (sink.Sink, error) {
	switch kind {
	case "stdout":
		return sink.NewStdout(os.Stdout), nil
	case "eventhub":
		connStr := os.Getenv("EVENTHUB_CONNECTION_STRING")
		hubName := os.Getenv("EVENTHUB_NAME")
		if connStr == "" || hubName == "" {
			return nil, fmt.Errorf("-sink=eventhub requires EVENTHUB_CONNECTION_STRING and EVENTHUB_NAME to be set")
		}
		return sink.NewEventHub(ctx, connStr, hubName)
	default:
		return nil, fmt.Errorf("unknown -sink %q (want stdout|eventhub)", kind)
	}
}

// nextBatch returns the transaction(s) produced by one tick in the given mode.
func nextBatch(mode string, g *inject.Generator, rng *rand.Rand) ([]transaction.Transaction, error) {
	switch mode {
	case "normal":
		return []transaction.Transaction{g.Normal()}, nil
	case "amount":
		return []transaction.Transaction{g.AmountOutlier()}, nil
	case "velocity":
		return g.VelocityBurst(8), nil
	case "geo":
		return g.ImpossibleTravel(), nil
	case "random":
		if rng.Float64() < anomalyInjectionRate {
			switch rng.Intn(3) {
			case 0:
				return []transaction.Transaction{g.AmountOutlier()}, nil
			case 1:
				return g.VelocityBurst(8), nil
			default:
				return g.ImpossibleTravel(), nil
			}
		}
		return []transaction.Transaction{g.Normal()}, nil
	default:
		return nil, fmt.Errorf("unknown mode %q (want normal|amount|velocity|geo|random)", mode)
	}
}
