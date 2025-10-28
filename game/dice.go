package game

import (
    "math/rand/v2"
    "fmt"
)


type dice struct {
    min int
    max int
}

func (d *dice) roll() int {
    num := rand.IntN(d.max + 1 - d.min) + d.min
    fmt.Println("dice rolled ", num)
    return num
}

func newDice() *dice {
    return &dice{
        min: 1,
        max: 6,
    }
}