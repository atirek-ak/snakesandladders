package game

import "fmt"

// enum
type gameState int
const (
    IN_PROGRESS gameState = iota
    FINISHED
)

type Game struct {
    board *board
    players []*player
    state gameState
    dice *dice
    curPlayer int
}

func NewGame() *Game {
    return &Game{
        board: newBoard(),
        players: func() []*player { p := make([]*player, 3); for i := range p { p[i] = newPlayer() }; return p }(),
        state: IN_PROGRESS,
        dice: newDice(),
        curPlayer: 0,
    }
}

func (g *Game) Start() {
	g.board.addRoad(1,25, LADDER)
	g.board.addRoad(10,55, LADDER)
	g.board.addRoad(23,65, LADDER)
	g.board.addRoad(44,90, LADDER)
	g.board.addRoad(78,25, SNAKE)
	g.board.addRoad(89,50, SNAKE)
	g.board.addRoad(29,5, SNAKE)

    for g.state != FINISHED {
        g.playTurn()
    }
}


func (g *Game) playTurn()  {
    diceRoll := g.dice.roll()

    newPosition := g.players[g.curPlayer].position + diceRoll
    if(newPosition >= g.board.size) {
    	g.updateTurn()
    	return
    }

    roadValue, ok := g.board.allRoads[newPosition]
    if ok {
    	fmt.Println("Jumped from ", roadValue.getStart(), " to ", roadValue.travel(), " type: ", roadValue.getType())
        newPosition = roadValue.travel()
    }
    g.players[g.curPlayer].move(newPosition)

    if(g.hasWon()) {
        fmt.Println("player ",g.curPlayer , " won")
        return
    }

    if diceRoll != 6 {
        g.updateTurn()
    }
}

func (g *Game) updateTurn()  {
    g.curPlayer = (g.curPlayer + 1) % len(g.players)
}


func (g *Game) hasWon() bool {
    if g.players[g.curPlayer].position == g.board.size -1 {
        g.state = FINISHED
        return true;
    }
    return false;
}