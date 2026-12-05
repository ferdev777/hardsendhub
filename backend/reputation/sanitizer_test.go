package reputation

import (
	"testing"
)

func TestSanitizeEmail(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Valid email", "user@gmail.com", "user@gmail.com"},
		{"Whitespace and uppercase", "  USER@gMAil.Com  ", "user@gmail.com"},
		{"Common typo gamil", "user@gamil.com", "user@gmail.com"},
		{"Common typo hotmial", "test@hotmial.com", "test@hotmail.com"},
		{"Common typo outlok", "info@outlok.com", "info@outlook.com"},
		{"Common typo yaho", "contact@yaho.com", "contact@yahoo.com"},
		{"Common typo homail", "cliente@homail.com", "cliente@hotmail.com"},
		{"Common typo hotamail", "cliente@hotamail.com", "cliente@hotmail.com"},
		{"Common typo gtmail", "cliente@gtmail.com", "cliente@gmail.com"},
		{"Common typo gmail.om", "cliente@gmail.om", "cliente@gmail.com"},
		{"Common typo icloud.com.ar", "cliente@icloud.com.ar", "cliente@icloud.com"},
		{"Common typo outllook.es", "cliente@outllook.es", "cliente@outlook.es"},
		{"Preserve valid yahoo.com.ar", "lonerialibertad@yahoo.com.ar", "lonerialibertad@yahoo.com.ar"},
		{"Preserve valid live.com.ar", "baseconcepcion@live.com.ar", "baseconcepcion@live.com.ar"},
		{"Preserve valid hotmail.com.ar", "carolinapetelin@hotmail.com.ar", "carolinapetelin@hotmail.com.ar"},
		{"Fix gmail.com.ar typo", "cliente@gmail.com.ar", "cliente@gmail.com"},
		{"Invalid format no domain", "user@", "user@"},
		{"Invalid format no at", "usergmail.com", "usergmail.com"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Sanitize(tt.input)
			if result.Fixed != tt.expected {
				t.Errorf("Sanitize(%q).Fixed = %q; want %q", tt.input, result.Fixed, tt.expected)
			}
		})
	}
}
