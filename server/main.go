package main

import (
	"cmp"
	"context"
	"embed"
	"flag"
	"log"
	"os"
	"os/signal"
	"runtime/debug"
	"sync"
	"syscall"
	"time"

	"github.com/swiftly-headquarters/minato/middleware"
	"github.com/swiftly-headquarters/minato/server"
	"github.com/swiftly-headquarters/minato/web"

	"github.com/swiftly-solution/swiftlys2.net/server/internal/apidocs"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/convars"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/docs"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/dumps"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/gameevents"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/github"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/llms"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/mcp"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/panorama"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/protobuf"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/schema"
	"github.com/swiftly-solution/swiftlys2.net/server/internal/search"
)

//go:embed all:dist
var dist embed.FS

func main() {
	addr := flag.String("addr", ":"+cmp.Or(os.Getenv("PORT"), "8080"), "listen address")
	dev := flag.Bool("dev", false, "proxy the web app to the Vite dev server on http://localhost:5173")
	proto := flag.String("proto", "", "write the gRPC contract (.proto) to this file and exit")
	flag.Parse()

	api := newAPI()
	if *proto != "" {
		if err := os.WriteFile(*proto, []byte(api.ProtoFile()), 0o644); err != nil {
			log.Fatal(err)
		}
		return
	}

	server.Handle(api, "GET /healthz", web.Live())
	site := webApp(*dev)
	api.Docs = site
	server.Handle(api, "/", middleware.Gzip()(site))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go warm(ctx)

	log.Printf("listening on %s", *addr)
	if err := api.Run(ctx, *addr); err != nil {
		log.Fatal(err)
	}
}

func newAPI() *server.API {
	api := server.New("swiftlys2", "1.0.0")
	api.GRPCService = "swiftlys2.v1.App"
	api.Use(middleware.RequestID(middleware.RequestIDConfig{}), middleware.Logger(nil))
	github.Register(api)
	schema.Register(api)
	convars.Register(api)
	gameevents.Register(api)
	protobuf.Register(api)
	panorama.Register(api)
	docs.Register(api)
	apidocs.Register(api)
	search.Register(api)
	mcp.Register(api)
	llms.Register(api)
	return api
}

func warm(ctx context.Context) {
	start := time.Now()
	var wg sync.WaitGroup
	run := func(name string, f func() error) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := f(); err != nil {
				log.Printf("warm %s: %v", name, err)
			}
		}()
	}
	run("github", func() error { github.Warm(ctx); return nil })
	run("docs", func() error { return docs.Warm(ctx) })
	for _, branch := range apidocs.Branches {
		run("api docs "+branch, func() error { _, err := apidocs.GetDump(ctx, branch); return err })
	}
	g := dumps.DefaultGameID
	run("schema", func() error { _, err := schema.GetDump(ctx, g, dumps.LatestRef); return err })
	run("entities", func() error { _, err := schema.GetEntitiesDump(ctx, g, dumps.LatestRef); return err })
	run("convars", func() error { _, err := convars.GetDump(ctx, g, dumps.LatestRef); return err })
	run("game events", func() error { _, err := gameevents.GetDump(ctx, g, dumps.LatestRef); return err })
	run("panorama", func() error { _, err := panorama.GetDump(ctx, g, dumps.LatestRef); return err })
	run("protobuf", func() error { _, err := protobuf.GetDump(ctx, g, dumps.LatestRef); return err })
	wg.Wait()
	debug.FreeOSMemory()
	log.Printf("warm: loaded in %s", time.Since(start).Round(time.Millisecond))
}
