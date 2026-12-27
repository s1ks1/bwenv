package appearance

import "testing"

func TestSafeTextRemovesTerminalCommandsAndSpoofing(t *testing.T) {
	for _, fixture := range []struct{ input, want string }{
		{"\x1b[31mProduction\x1b[0m\n vault", "Production vault"},
		{"Team\x1b]52;c;Y2xpcGJvYXJk\a Vault", "Team Vault"},
		{"\x1b]8;;https://example.invalid\x1b\\Team\x1b]8;;\x1b\\", "Team"},
		{"A\r\nB\tC\x00\x7f", "A B C"},
		{"\u202eProduction\u2066\u200e", "Production"},
		{"Čuvaj 👩‍💻 🔐", "Čuvaj 👩‍💻 🔐"},
	} {
		if got := SafeText(fixture.input); got != fixture.want {
			t.Errorf("SafeText(%q) = %q, want %q", fixture.input, got, fixture.want)
		}
	}
}
