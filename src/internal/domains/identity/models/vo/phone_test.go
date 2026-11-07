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
