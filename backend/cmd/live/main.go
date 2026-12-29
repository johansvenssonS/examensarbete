package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/go-gst/go-gst/pkg/gst"
	"github.com/johansvenssonS/examensarbete/backend/internal/config"
	"github.com/johansvenssonS/examensarbete/backend/internal/pipeline"
)

func main() {

	cfg, err := config.Load()

	if err != nil {
		fmt.Println("Ogiltig konfig", err)
		os.Exit(1)
	}

	gst.Init()

	//för att stoppa loopen ctrl c i terminal
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	videoSpecs := configSetup(cfg) + " ! decodebin ! watchdog timeout=10000 ! videoconvert !  clockoverlay ! videoconvert" + 
	" ! tee name=t"+
	" t. ! queue ! autovideosink" +
	" t. ! queue ! progressreport name=analys update-freq=2 ! fakesink"
	// Lek för svartvitt föntser för att jämföra strömmarna
	//" t. ! queue ! videoscale ! video/x-raw,width=640,height=360 ! videobalance saturation=0 ! videoconvert ! autovideosink"
	//video/x-raw,width=640,height=360

	//err = pipeline.Run(ctx, videoSpecs)
	err = pipeline.RunWithRetry(ctx, videoSpecs, 3*time.Second)

	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Println("pipelinen misslyckades: ", err)
		os.Exit(1)
	}

	fmt.Println("Stoppad")


}

func configSetup(cfg config.Config) string {
	switch cfg.Source {
	case config.SourceRTSP:
		return fmt.Sprintf("rtspsrc location=%s protocols=tcp latency=200", cfg.RTSPURL)
	default:
		return "videotestsrc is-live=true" //num-buffers=100
	}
}
