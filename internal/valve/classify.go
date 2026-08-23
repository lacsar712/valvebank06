package valve

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("valvebank retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	// 必须同时携带 ErrRetryable 哨兵与原始根因，否则下游既无法按 %w 透传错误，
	// 也无法在分类/日志里看到出站失败的根因（原实现只 wrap 哨兵，丢掉了 err）。
	return fmt.Errorf("%s: %w: %w", op, ErrRetryable, err)
}

func IsRetryable(err error) bool {
	return errors.Is(err, ErrRetryable)
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	return "terminal"
}
