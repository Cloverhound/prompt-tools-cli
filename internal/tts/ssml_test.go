package tts

import "testing"

func TestSSMLToText(t *testing.T) {
	cases := []struct{ in, want string }{
		{`<speak>Hello world</speak>`, "Hello world"},
		{`<speak>Press 1 for sales.<break time="500ms"/>Press 2 for support.</speak>`, "Press 1 for sales... Press 2 for support."},
		{`<speak>Welcome to <sub alias="Cloverhound">CH</sub>.</speak>`, "Welcome to Cloverhound."},
		{`<speak><emphasis level="strong">Hello</emphasis>, world</speak>`, "Hello, world"},
		{`<speak><p><s>One.</s><s>Two.</s></p></speak>`, "One. Two."},
		{`<speak>Call <say-as interpret-as="telephone">555-0100</say-as> &amp; ask</speak>`, "Call 555-0100 & ask"},
	}
	for _, c := range cases {
		if got := ssmlToText(c.in); got != c.want {
			t.Errorf("ssmlToText(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
