package game

import "fmt"

type player struct {
    position int
}

func (p *player) move(position int)  {
    p.position = position
    fmt.Println("player moved to position ", position)
}

func newPlayer() *player {
    return &player{
        position: 0,
    }
}