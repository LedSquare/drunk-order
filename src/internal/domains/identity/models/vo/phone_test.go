package vo

import "testing"

func TestNewPhone(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"already E.164", "+79991234567", "+79991234567"},
		{"spaces and dashes", "+7 999 123-45-67", "+79991234567"},
		{"trunk prefix 8", "8 (999) 123-45-67", "+79991234567"},
		{"trunk prefix 8 digits only", "89991234567", "+79991234567"},
		{"country code without plus", "79991234567", "+79991234567"},
		{"national only", "9991234567", "+79991234567"},
		{"national with dots", "999.123.45.67", "+79991234567"},
		{"foreign number", "+14155552671", "+14155552671"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := NewPhone(c.in)
			if err != nil {
				t.Fatalf("NewPhone(%q): %v", c.in, err)
			}
			if got.Value() != c.want {
				t.Fatalf("NewPhone(%q) = %q, want %q", c.in, got.Value(), c.want)
			}
		})
	}
}

func TestNewPhoneInvalid(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"too short", "12345"},
		{"too long", "+799912345678901234"},
		{"letters", "8 999 123-45-67 доб 5"},
		{"only separators", "+ - ()"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if _, err := NewPhone(c.in); err == nil {
				t.Fatalf("NewPhone(%q) must fail", c.in)
			}
		})
	}
}

func TestPhoneFromDB(t *testing.T) {
	empty, err := PhoneFromDB("")
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	if !empty.IsZero() {
		t.Fatalf("empty must give zero VO, got %q", empty.Value())
	}

	// Строка, записанная до нормализации, приводится к E.164 при чтении.
	legacy, err := PhoneFromDB("8 999 123-45-67")
	if err != nil {
		t.Fatalf("legacy: %v", err)
	}
	if legacy.Value() != "+79991234567" {
		t.Fatalf("legacy = %q, want +79991234567", legacy.Value())
	}
}

func TestPhoneScan(t *testing.T) {
	var p Phone

	if err := p.Scan([]byte("8 (999) 123-45-67")); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if p.Value() != "+79991234567" {
		t.Fatalf("scan = %q, want +79991234567", p.Value())
	}

	if err := p.Scan(""); err != nil {
		t.Fatalf("scan empty: %v", err)
	}
	if !p.IsZero() {
		t.Fatalf("scan empty must reset, got %q", p.Value())
	}

	if err := p.Scan([]byte("not a phone")); err == nil {
		t.Fatal("scan of invalid phone must fail")
	}
}
