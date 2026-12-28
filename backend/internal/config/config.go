package config

//Modul för att justera konfig för test/rtsp ström
//os är bibliotek för att få tillgång till miljö/terminalen.
import (
	"fmt"
	"os"
)

// En typ för Källa
type Source string

// Go variant på ENUMS ?
const (
	SourceTest Source = "test"
	SourceRTSP Source = "rtsp"
)

// Stor bokstav på första bokstav styr public/private synlighet utanför package.
type Config struct {
	Source  Source
	RTSPURL string
}

func Load() (Config, error) {
	input := os.Getenv("SOURCE")

	switch Source(input) {
	case "", SourceTest:
		return Config{Source: SourceTest}, nil
	case SourceRTSP:
		rtspURL := os.Getenv("RTSP_URL")
		if rtspURL == "" {
			return Config{}, fmt.Errorf("RTSP_URL saknas, krävs när SOURCE=rtsp")
		}
		return Config{Source: SourceRTSP, RTSPURL: rtspURL}, nil
	default:
		return Config{}, fmt.Errorf("SOURCE=%q är okänd källa, förväntade test eller rtsp", input)
	}
}
