package main

import "testing"

func TestCLIFlagsValidate(t *testing.T) {
	cases := []struct {
		name    string
		flags   cliFlags
		wantErr bool
	}{
		{"interactive", cliFlags{contextLimit: -1}, false},
		{"prompt", cliFlags{prompt: "hi", contextLimit: -1}, false},
		{"stdio", cliFlags{stdioMode: true, contextLimit: 0}, false},
		{"acp and stdio", cliFlags{acpMode: true, stdioMode: true, contextLimit: -1}, true},
		{"stdio and prompt", cliFlags{stdioMode: true, prompt: "hi", contextLimit: -1}, true},
		{"acp and prompt", cliFlags{acpMode: true, prompt: "hi", contextLimit: -1}, true},
		{"negative limit", cliFlags{contextLimit: -2}, true},
	}
	for _, tc := range cases {
		if err := tc.flags.validate(); (err != nil) != tc.wantErr {
			t.Fatalf("%s: err = %v, wantErr %v", tc.name, err, tc.wantErr)
		}
	}
}
