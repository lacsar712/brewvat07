package brew

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("brewvat retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	// Wrap both the retryable sentinel and the original cause so that
	// errors.Is keeps the retry semantics alive once wrapped and the CIP
	// work-order note still records why the circuit failed.
	return fmt.Errorf("%s: %w: %w", op, ErrRetryable, err)
}

func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrRetryable) {
		return true
	}
	return false
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	// A wrapped retryable error must stay retryable: the tank-temp or CIP
	// loop fault was wrapped on the way out, so use errors.Is rather than a
	// direct equality check that would misjudge the wrapped value as terminal.
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
