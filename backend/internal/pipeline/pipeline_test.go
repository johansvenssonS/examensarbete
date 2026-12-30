package pipeline

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/go-gst/go-gst/pkg/gst"
)

func TestMain(m *testing.M) {
	gst.Init()

	//Detta gör testet, och skickar en exit kod till os (terminal)
	os.Exit(m.Run())
}

// Test för att se så errorn ErrEOS ska skickas/kastas
func TestRun_EOS(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	err := Run(ctx, "videotestsrc num-buffers=30 ! fakesink")

	if !errors.Is(err, ErrEOS) {
		t.Fatalf("fick %v, förväntade ErrEOS", err)
	}
}

func TestRun_Errors(t *testing.T) {
	tests := []struct {
		name        string
		videoSpecs  string
		wantInvalid bool
	}{
		{name: "okänt element", videoSpecs: "videotestsrc ! finnsinte", wantInvalid: true},
		{name: "bara ett element", videoSpecs: "videotestsrc", wantInvalid: true},
		{name: "fel under körning", videoSpecs: "filesrc location=/finns/inte ! fakesink", wantInvalid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			err := Run(ctx, tt.videoSpecs)

			//Kom inget fel?
			if err == nil {
				t.Fatal("inget fel")
			}

			//Tog tiden för körningen slut när vi testa?
			if ctx.Err() != nil {
				t.Fatal("tested tog för lång tid")
			}

			//Har vi rätt fel ?
			if errors.Is(err, ErrInvalidPipeline) != tt.wantInvalid {
				t.Fatalf("fel = %v som skulle vara: %v", err, tt.wantInvalid)
			}
		})
	}
}


func TestRun_Canceled(t *testing.T){
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	time.AfterFunc(100*time.Millisecond, cancel)

	err := Run(ctx, "videotestsrc is-live=true ! fakesink")

	if !errors.Is(err, context.Canceled){
		t.Fatalf("fick %v, förväntade context.Canceled", err)
	}
}

func TestRun_Retry(t *testing.T){
	tests := []struct {
		name string
		videoSpecs string
		want error
	}{
		{name:"ogiltig pipeline avslutar reconnect", videoSpecs:"videotestsrc ! finnsinte", want:ErrInvalidPipeline},
		{name:"Avbröt under reconnect", videoSpecs: "filesrc location=/finns/inte ! fakesink", want:context.Canceled},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t*testing.T){
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()

			time.AfterFunc(100*time.Millisecond, cancel)

			err := RunWithRetry(ctx, tt.videoSpecs, time.Hour)

			if !errors.Is(err, tt.want){
				t.Fatalf("fick %v förväntade: %v", err, tt.want)
			}

		})
	}
}