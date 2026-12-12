package boot

import "testing"

func TestNormalizeAddrAndExtractPort(t *testing.T) {
	cases := []struct {
		in       string
		wantAddr string
		wantPort string
	}{
		{"", ":8080", "8080"},
		{"8080", ":8080", "8080"},
		{":9090", ":9090", "9090"},
		{"127.0.0.1:7000", "127.0.0.1:7000", "7000"},
	}

	for _, tc := range cases {
		if got := NormalizeAddr(tc.in); got != tc.wantAddr {
			t.Errorf("NormalizeAddr(%q) = %q, want %q", tc.in, got, tc.wantAddr)
		}
		if got := ExtractPort(tc.in); got != tc.wantPort {
			t.Errorf("ExtractPort(%q) = %q, want %q", tc.in, got, tc.wantPort)
		}
	}
}

func TestResolveMode(t *testing.T) {
	cases := []struct {
		name string
		args []string
		goos string
		want Mode
	}{
		{"explicit tray on linux", []string{"app", "tray"}, "linux", ModeTray},
		{"explicit console on darwin", []string{"app", "console"}, "darwin", ModeDaemon},
		{"explicit run on windows", []string{"app.exe", "run"}, "windows", ModeDaemon},
		{"daemon start on darwin", []string{"app", "start"}, "darwin", ModeDaemon},
		{"daemon status on windows", []string{"app.exe", "status"}, "windows", ModeDaemon},
		{"default darwin -> tray", []string{"app"}, "darwin", ModeTray},
		{"default windows -> tray", []string{"app.exe"}, "windows", ModeTray},
		{"default linux -> daemon", []string{"app"}, "linux", ModeDaemon},
		{"tray binary name on linux -> tray", []string{"app_tray"}, "linux", ModeTray},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveMode(tc.args, tc.goos); got != tc.want {
				t.Errorf("ResolveMode(%v, %q) = %q, want %q", tc.args, tc.goos, got, tc.want)
			}
		})
	}
}
