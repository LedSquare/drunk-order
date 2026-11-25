package verifycode

import (
	"errors"
	"time"
)

const (
	SubjectKey = "code_verify:"
	CodeTTL    = time.Minute * 15
)

var ErrGenerate error = errors.New("adapter generate")

type CodeLimiter interface {
	Try(subjectKey string) bool
	FlushByKey(subjectKey string)
}
