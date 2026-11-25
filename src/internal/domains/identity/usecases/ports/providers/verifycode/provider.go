package verifycode

type Verifier interface {
	Generate() string
	Send(code string, subject string) error
	Verify(code string, subject string) error
}
