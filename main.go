package main

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"slouchdog/bridge"
	"slouchdog/tdlib"
	"sync"
	"syscall"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type Typed struct {
	T string `json:"@type"`
}

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGINT,
	)
	defer stop()

	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		log.Printf("NATS_URL is empty, embedded NATS is starting...")

		natsURL = nats.DefaultURL

		opts := &server.Options{
			JetStream: true,
		}

		ns, err := server.NewServer(opts)
		if err != nil {
			log.Fatal(err)
		}

		go ns.Start()

		if ns.ReadyForConnections(4 * time.Second) {
			log.Printf("ebedded NATS started at %s", nats.DefaultURL)
		} else {
			log.Fatal("NATS not ready")
		}
	}

	bridge, err := bridge.Connect(ctx, natsURL)
	if err != nil {
		log.Fatalln(err)
	}
	defer bridge.Drain()

	td, err := tdlib.Init()
	if err != nil {
		log.Fatalln(err)
	}
	td.SetLogVerbosityLevel(tdlib.Fatal)
	defer td.Destroy()

	var wg sync.WaitGroup
	wg.Go(func() { forwardMethods(ctx, td, bridge) })
	wg.Go(func() { forwardUpdates(ctx, td, bridge) })
	wg.Wait()
}

func forwardMethods(ctx context.Context, td *tdlib.TDLib, bridge *bridge.Bridge) {
	err := bridge.Consume(ctx, func(msg jetstream.Msg) {
		data := msg.Data()

		var s Typed

		err := json.Unmarshal(data, &s)
		if err != nil {
			log.Println(err)
		}

		log.Printf("[NATS -> TD] %s", s.T)

		td.SendJSON(string(data))
		msg.DoubleAck(ctx)
	})
	if err != nil {
		log.Fatalln(err)
	}
}

func forwardUpdates(ctx context.Context, td *tdlib.TDLib, bridge *bridge.Bridge) {
	for update := range td.Updates(ctx) {
		var s Typed

		err := json.Unmarshal([]byte(update), &s)
		if err != nil {
			log.Println(err)
			continue
		}

		log.Printf("[TD -> NATS] %s", s.T)

		bridge.EmitUpdate(s.T, []byte(update))
	}
}
