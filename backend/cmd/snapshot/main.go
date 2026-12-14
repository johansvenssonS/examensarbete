package main

import (
	"context"
	"fmt"

	"github.com/go-gst/go-gst/pkg/gst"
)


func main(){
	fmt.Println("Main körs...")


	ctx := context.Background()

	gst.Init()


	//TODO fixa hantering av Miljövariabel
	res, err := gst.ParseLaunch("rtspsrc location=rtsp://<ip-adress>:8080/h264_ulaw.sdp protocols=tcp latency=200  ! decodebin ! clockoverlay ! videoconvert  ! jpegenc snapshot=true  ! filesink location=snapshot1-test.jpg")



	if err != nil {
		fmt.Println("Något gick fel", err)
		return
	}


	pipeline , ok := res.(gst.Pipeline)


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