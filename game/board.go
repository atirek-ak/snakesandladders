package game

type board struct{
    size int
    allRoads map[int]road
}

func (b *board) addRoad(start, end int, roadType roadType)  {
    if(roadType == SNAKE) {
        b.allRoads[start] = newSnake(start, end)
    } else {
        b.allRoads[start] = newLadder(start, end)
    }

}

func newBoard() *board {
    return &board{
        size:     100,
        allRoads: make(map[int]road),
    }
}