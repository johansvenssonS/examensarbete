package pipeline

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-gst/go-gst/pkg/gst"
)

//Stor bokstav = synlig utanför paket public?
	var ErrEOS = errors.New("strömmen tog slut")

	var ErrInvalidPipeline = errors.New("ogiltig Pipeline konfig")


func Run(ctx context.Context, description string) error {

	element, err := gst.ParseLaunch(description)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPipeline, err)
	}

	pipeline, ok := element.(gst.Pipeline)

	if !ok {
		return fmt.Errorf("%w: fick inte tbx en pipeline", ErrInvalidPipeline)
	}

	defer pipeline.SetState(gst.StateNull)

	//Hämta msg
	messages := pipeline.GetBus().Messages(ctx)

	//dra igång pipelinen, spara i variabel för felhantering
	stateChecker := pipeline.SetState(gst.StatePlaying)

	if stateChecker == gst.StateChangeFailure {
		fmt.Println("Kunde inte starta pipeline, väntar på orsak från buss")
	}
	
	//Loopa igenom msg som kommer längs pipelinen.
	for msg := range messages {
		switch msg.Type() {
		case gst.MessageEOS:
			return ErrEOS
		case gst.MessageError:
			debug, gerr := msg.ParseError()
			return fmt.Errorf("pipeline: %w (debug: %s)", gerr, debug)
		case gst.MessageStateChanged:
			if msg.Source().GetName() == pipeline.GetName() {
				oldState, newState, _ := msg.ParseStateChanged()
				fmt.Printf("Avsändare: %s ", msg.Source().GetName())
				fmt.Printf("State: %s -> %s\n", oldState, newState)
			}
		}
	}
	return ctx.Err()
}


func RunWithRetry(ctx context.Context, description string, interval time.Duration) error{
	for attempt := 1; ; attempt++ {
		err := Run(ctx, description)
		
		if errors.Is(err, ErrInvalidPipeline){
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		fmt.Printf("försök %d avbröts: %v, försöker igen om %s\n" ,attempt, err, interval)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

