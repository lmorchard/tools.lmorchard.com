package main

import (
	"fmt"
	"log"
	"os"

	"github.com/lmorchard/tools.lmorchard.com/internal/config"
	"github.com/lmorchard/tools.lmorchard.com/internal/linkding"
	"github.com/lmorchard/tools.lmorchard.com/internal/localtools"
	"github.com/lmorchard/tools.lmorchard.com/internal/site"
)

func main() {
	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	local, err := localtools.Scan(cfg.ToolsDir, cfg.SiteURL)
	if err != nil {
		log.Fatalf("scan %s: %v", cfg.ToolsDir, err)
	}
	logf(cfg, "scanned %d widget(s) in %s", len(local), cfg.ToolsDir)

	tools := local
	if cfg.NeedsLinkding() {
		client := linkding.New(cfg.LinkdingURL, cfg.LinkdingToken)
		marks, err := client.ListTagged(cfg.Tag)
		if err != nil {
			// Fail open: a Linkding outage must not cost you the widgets.
			log.Printf("linkding fetch failed, building from local widgets only: %v", err)
		} else {
			logf(cfg, "fetched %d bookmark(s) tagged %q", len(marks), cfg.Tag)
			tools = site.Merge(local, marks)
		}
	} else {
		logf(cfg, "offline: catalog built from local widgets only")
	}

	var hosted, external int
	for _, t := range tools {
		if t.Hosted {
			hosted++
		} else {
			external++
		}
	}

	if err := site.Build(cfg, tools); err != nil {
		log.Fatalf("build: %v", err)
	}
	fmt.Printf("built %d entr%s (%d hosted, %d external) into %s\n",
		len(tools), plural(len(tools)), hosted, external, cfg.OutDir)
}

func logf(cfg *config.Config, format string, args ...any) {
	if cfg.Verbose {
		log.Printf(format, args...)
	}
}

func plural(n int) string {
	if n == 1 {
		return "y"
	}
	return "ies"
}
