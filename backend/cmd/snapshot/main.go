package main

import (
	"context"
	"fmt"
	"os"

	"github.com/go-gst/go-gst/pkg/gst"
	"github.com/johansvenssonS/examensarbete/backend/internal/config"
)

func main() {
	//fmt.Println("Main körs...")

	cfg, err := config.Load()

	if err != nil {
		fmt.Println("Ogiltig konfiguaration:", err)
		os.Exit(1)
	}

		gst.Init()

	videoSpecs := configSetup(cfg) + " ! clockoverlay ! videoconvert ! jpegenc snapshot=true ! filesink location=snapshot3-test.jpg"
	res, err := gst.ParseLaunch(videoSpecs)

	if err != nil {
		fmt.Println("något gick fel", err)
		return
	}

	ctx := context.Background()



	
	//res, err := gst.ParseLaunch("rtspsrc location=rtsp://<ip-adress>:8080/h264_ulaw.sdp protocols=tcp latency=200  ! decodebin ! clockoverlay ! videoconvert  ! jpegenc snapshot=true  ! filesink location=snapshot1-test.jpg")

	//TODO fixa hantering av Miljövariabel
	//res, err := gst.ParseLaunch("rtspsrc location=rtsp://<ip-adress>:8080/h264_ulaw.sdp protocols=tcp latency=200  ! decodebin ! clockoverlay ! videoconvert  ! jpegenc snapshot=true  ! filesink location=snapshot1-test.jpg")

	if err != nil {
		fmt.Println("Något gick fel", err)
		return
	}

	pipeline, ok := res.(gst.Pipeline)

	if !ok {
		fmt.Println("resultatet är ingen Pipeline")
		return
	}

	defer pipeline.SetState(gst.StateNull)

	pipeline.SetState(gst.StatePlaying)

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
}
//Funktion för att byta config, man skickar in i terminal vid go run vad som ska köras 
func configSetup(cfg config.Config) string {
	switch cfg.Source {
	case config.SourceRTSP:
		return fmt.Sprintf("rtspsrc location=%s protocols=tcp latency=200 ! decodebin", cfg.RTSPURL)
	default:
		return "videotestsrc"
	}
}
