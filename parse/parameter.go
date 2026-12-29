package parse

import (
	"fmt"
	"strconv"
	"strings"
)

type Target struct {
	path  string
	linum int
}

func (t *Target) Path() string {
	return t.path
}

func (t *Target) Linum() (int, bool) {
	return t.linum, t.linum > 0
}

func (t *Target) String() string {
	if t.linum < 1 {
		return t.path
	}
	return fmt.Sprintf("%s:%d", t.path, t.linum)
}

func NewTarget(path string, linum int) *Target {
	return &Target{
		path:  path,
		linum: linum,
	}
}

func NewPathTarget(path string) *Target {
	return NewTarget(path, -1)
}

func ReadTarget(value string) (*Target, error) {
	if xs := strings.SplitN(value, ":", 2); len(xs) == 2 {
		linum, err := strconv.Atoi(xs[1])
		if err != nil {
			return nil, fmt.Errorf("invalid target %s, %w", value, err)
		}
		return NewTarget(xs[0], linum), nil
	}

	return NewPathTarget(value), nil
}
