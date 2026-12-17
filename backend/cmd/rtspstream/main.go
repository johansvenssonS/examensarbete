package main

import (
	"context"
	"fmt"

	"github.com/go-gst/go-gst/pkg/gst"
)

// Funktion för att testa gst
func main() {
	//Debug
	fmt.Println("inne i main")


	//Context är en Go mekanism för att avbryta saker som väntar ? återkomm till detta
	ctx := context.Background()

	//Initiera gStreamer biblioteket
	gst.Init()

	//Skapa pipelinen, Skapar element videotestsrc, autovideosink och kopplar ihop dom ? Här har vi en pipeline men inget händer, tillstånd = NULL
	// ParseLaunch returnerar element, error(potenitellt)
	// num-buffers definerar max antal bilder som vi skickar, här skickar vi 150 och med 30fps blir det 5 sekunder
	res, err := gst.ParseLaunch("rtspsrc location=rtsp://<ip>:8080/h264_ulaw.sdp protocols=tcp latency=200 ! decodebin ! videoconvert ! autovideosink ")

	//errorhantering
	if err != nil {
		fmt.Println("Något gick fel", err)
		return
	}

	// Här så kontrollerar vi att resultatet ifrån parseLaucnh faktiskt är en gst Pipeline med gst.Pipeline
	pipeline, ok := res.(gst.Pipeline)

	//errorhantering
	if !ok {
		fmt.Println("Resultatet är ingen Pipeline")
		return
	}

	//Defer är finally i GO, registrerar städningen körs när main avslutas, men gäller bara för returns som kommer nedan/efter defer.
	defer pipeline.SetState(gst.StateNull)

	// Här går pipelinen igenom tillstånden NULL->READY->PAUSED->PLAYING
	pipeline.SetState(gst.StatePlaying)

	//Här håller vi main funktionen i liv i 5 sekunder, vi pausar kod exekveraren och håller den på denna rad.
	//time.Sleep(5* time.Second)


	//Här håller vi koll på bussens meddelande och när det kommer så kör vi loopen .
	//Vi har just nu bara EOS och error typ på msg, antar att det finns fler? 
	for msg := range pipeline.GetBus().Messages(ctx) {
		switch msg.Type() {
		case gst.MessageEOS:
			fmt.Println("END OF STREAM")
			return
		case gst.MessageError:
			_, err := msg.ParseError()
			fmt.Println("Något gick fel", err)
			return
		//För att få ut alla meddelanden som loopen får, alltså alla som buss får under flödet.
		default:
			fmt.Println("meddelande:", msg.Type())

		}
	}

	//Här sätter vi State till null och avlustar pipelinen, stänger fönstret, frigör minnet/trådarna
	//pipeline.SetState(gst.StateNull)
}
