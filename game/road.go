package game


// enum
type roadType int
const (
    SNAKE roadType = iota
    LADDER
)

// interface
type road interface {
    travel() int
}

// implementation
type snake struct {
    start, end int
    roadType roadType
}

func (s *snake) travel() int {
    return s.end
}

func newSnake(start int, end int) *snake {
    return &snake{
        start:     start,
        end: end,
        roadType: SNAKE,
    }
}

type ladder struct {
    start, end int
    roadType roadType
}

func (l *ladder) travel() int {
    return l.end
}

func newLadder(start int, end int) *ladder {
    return &ladder{
        start:     start,
        end: end,
        roadType: LADDER,
    }
}