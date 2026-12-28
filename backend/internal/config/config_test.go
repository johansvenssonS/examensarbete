package config

import "testing"

func TestLoad_DefaultIsTest(t *testing.T) {
	tests := []struct {
		name    string
		source  string
		rtspURL string
		want    Config
		wantErr bool
	}{
		{name: "inget satt", want: Config{Source: SourceTest}, wantErr: false},
		{name: "uttrycket test", source: "test", want: Config{Source: SourceTest}, wantErr: false},
		{name: "rtsp med url", source: "rtsp", rtspURL: "rtsp://test.invalid/stream", want: Config{Source: SourceRTSP, RTSPURL: "rtsp://test.invalid/stream"}, wantErr: false},
		{name: "rtsp utan url", source: "rtsp", want: Config{}, wantErr: true},
		{name: "okänd källa ", source: "rstp", want: Config{}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SOURCE", tt.source)
			t.Setenv("RTSP_URL", tt.rtspURL)
			got, err := Load()

			if (err != nil) != tt.wantErr {
				t.Fatalf("fel = %v förväntade fel: %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			if got != tt.want {
				t.Errorf("fick %v, förväntade %+v", got, tt.want)
			}
		})

	}

	t.Setenv("SOURCE", "")
	t.Setenv("RTSP_URL", "")

	got, err := Load()
	if err != nil {
		t.Fatalf("oväntat fel: %v", err)
	}
	if got.Source != SourceTest {
		t.Errorf("Source = %q, förväntade %q", got.Source, SourceTest)
	}
}

///go test -v ./internal/config
