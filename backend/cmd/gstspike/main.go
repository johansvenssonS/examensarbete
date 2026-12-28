package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-gst/go-gst/pkg/gst"
	"github.com/johansvenssonS/examensarbete/backend/internal/config"
)

// Funktion för att testa gst
func main() {
	cfg, err := config.Load()

	if err != nil {
		fmt.Println("Ogiltig konfiguaration:", err)
		os.Exit(1)
	}

		gst.Init()

	videoSpecs := configSetup(cfg) + " ! clockoverlay ! videoconvert ! jpegenc snapshot=true ! filesink location=gstspike-test.jpg"
	res, err := gst.ParseLaunch(videoSpecs)

	if err != nil {
		fmt.Println("något gick fel", err)
		return
	}

	ctx := context.Background()



	
	//res, err := gst.ParseLaunch("rtspsrc location=rtsp://<ip-adress>:8080/h264_ulaw.sdp protocols=tcp latency=200  ! decodebin ! clockoverlay ! videoconvert  ! jpegenc snapshot=true  ! filesink location=snapshot1-test.jpg")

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

func configSetup(cfg config.Config) string {
	switch cfg.Source {
	case config.SourceRTSP:
		return fmt.Sprintf("rtspsrc location=%s protocols=tcp latency=200 ! decodebin", cfg.RTSPURL)
	default:
		return "videotestsrc"
	}
}
