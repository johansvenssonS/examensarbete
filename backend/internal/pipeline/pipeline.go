package pipeline

import (
	"context"
	"fmt"

	"github.com/go-gst/go-gst/pkg/gst"
)

func Run(ctx context.Context, description string) error {

	element, err := gst.ParseLaunch(description)
	if err != nil {
		return fmt.Errorf("parsa pipeline: %w", err)
	}

	pipeline, ok := element.(gst.Pipeline)

	if !ok {
		return fmt.Errorf("ingen pipeline skapades")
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
			fmt.Println("EOS")
			return nil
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
