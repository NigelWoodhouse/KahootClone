package service

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
	"quiz.com/quiz/internal/entity"
)

type Player struct {
	Id                uuid.UUID       `json:"id"`
	Name              string          `json:"name"`
	Connection        *websocket.Conn `json:"-"`
	Points            int             `json:"-"`
	LastAwardedPoints int             `json:"-"`
	Answered          bool            `json:"-"`
	AnsweredCorrectly bool            `json:"-"`
}

type GameState int

const (
	LobbyState GameState = iota
	PlayState
	IntermissionState
	RevealState
	EndState
)

type LeaderboardEntry struct {
	Name   string `json:"name"`
	Points int    `json:"points"`
}

type Game struct {
	Id              uuid.UUID
	Quiz            entity.Quiz
	CurrentQuestion int
	Code            string
	State           GameState
	Ended           bool
	Time            int
	Players         []*Player

	Host       *websocket.Conn
	netService *NetService
	mu         sync.Mutex
}

func generateCode() string {
	return strconv.Itoa(1000 + rand.Intn(9000))
}

func newGame(quiz entity.Quiz, host *websocket.Conn, netService *NetService) Game {
	return Game{
		Id:              uuid.New(),
		Quiz:            quiz,
		Code:            generateCode(),
		Players:         []*Player{},
		State:           LobbyState,
		CurrentQuestion: -1,
		Time:            60,
		Host:            host,
		netService:      netService,
	}
}

func (g *Game) StartOrSkip() {
	g.mu.Lock()
	defer g.mu.Unlock()

	switch g.State {
	case LobbyState:
		g.startLocked()
	case PlayState:
		g.endQuestionLocked()
	case RevealState:
		g.intermissionLocked()
	case IntermissionState:
		g.nextQuestionLocked()
	}
}

func (g *Game) EndQuestion() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.endQuestionLocked()
}

func (g *Game) endQuestionLocked() {
	if g.State == PlayState {
		g.revealLocked()
	}
}

func (g *Game) Start() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.startLocked()
}

func (g *Game) startLocked() {
	g.changeStateLocked(PlayState)
	g.nextQuestionLocked()

	go func() {
		for {
			g.mu.Lock()
			ended := g.Ended
			if !ended {
				g.tickLocked()
			}
			g.mu.Unlock()

			if ended {
				return
			}

			time.Sleep(time.Second)
		}
	}()
}

func (g *Game) ResetPlayerAnswerStates() {
	for _, player := range g.Players {
		player.Answered = false
		player.AnsweredCorrectly = false
	}
}

func (g *Game) End() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.endLocked()
}

func (g *Game) endLocked() {
	g.Ended = true
	g.changeStateLocked(EndState)

	packet := LeaderboardPacket{
		Points: g.getLeaderboard(),
	}
	g.netService.SendPacket(g.Host, packet)
	for _, player := range g.Players {
		g.netService.SendPacket(player.Connection, packet)
	}
}

func (g *Game) NextQuestion() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.nextQuestionLocked()
}

func (g *Game) nextQuestionLocked() {
	g.CurrentQuestion++

	if g.CurrentQuestion >= len(g.Quiz.Questions) {
		g.endLocked()
		return
	}

	g.ResetPlayerAnswerStates()
	g.changeStateLocked(PlayState)

	currentQuestion := g.getCurrentQuestion()
	g.Time = currentQuestion.Time

	g.netService.SendPacket(g.Host, QuestionShowPacket{
		Question: currentQuestion,
	})
}

func (g *Game) sendPlayerRevealsLocked() {
	for _, player := range g.Players {
		if !player.Answered {
			player.LastAwardedPoints = 0
		}

		g.netService.SendPacket(player.Connection, PlayerRevealPacket{
			Points: player.LastAwardedPoints,
		})
	}
}

func (g *Game) Reveal() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.revealLocked()
}

func (g *Game) revealLocked() {
	g.Time = 5
	g.sendPlayerRevealsLocked()
	g.changeStateLocked(RevealState)
}

func (g *Game) Tick() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.tickLocked()
}

func (g *Game) tickLocked() {
	g.Time--
	g.netService.SendPacket(g.Host, TickPacket{
		Tick: g.Time,
	})

	if g.Time == 0 {
		switch g.State {
		case PlayState:
			g.revealLocked()
		case RevealState:
			g.intermissionLocked()
		case IntermissionState:
			g.nextQuestionLocked()
		}
	}
}

func (g *Game) Intermission() {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.intermissionLocked()
}

func (g *Game) intermissionLocked() {
	g.Time = 10
	g.changeStateLocked(IntermissionState)

	// var intermissionImage string
	var questionName string
	if g.CurrentQuestion >= 0 && g.CurrentQuestion < len(g.Quiz.Questions) {
		currentQ := g.Quiz.Questions[g.CurrentQuestion]
		// intermissionImage = currentQ.IntermissionImage
		questionName = currentQ.Name
	}
	packet := LeaderboardPacket{
		Points:       g.getLeaderboard(),
		QuestionName: questionName,
	}
	g.netService.SendPacket(g.Host, packet)
	for _, player := range g.Players {
		g.netService.SendPacket(player.Connection, packet)
	}
}

func (g *Game) getLeaderboard() []LeaderboardEntry {
	sort.Slice(g.Players, func(i, j int) bool {
		return g.Players[i].Points > g.Players[j].Points
	})

	leaderboard := []LeaderboardEntry{}
	for i := 0; i < len(g.Players); i++ {
		player := g.Players[i]
		leaderboard = append(leaderboard, LeaderboardEntry{
			Name:   player.Name,
			Points: player.Points,
		})
	}

	return leaderboard
}

func (g *Game) ChangeState(state GameState) {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.changeStateLocked(state)
}

func (g *Game) changeStateLocked(state GameState) {
	g.State = state
	g.broadcastPacketLocked(ChangeGameStatePacket{
		State: state,
	}, true)
}

func (g *Game) BroadcastPacket(packet any, includeHost bool) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	return g.broadcastPacketLocked(packet, includeHost)
}

func (g *Game) broadcastPacketLocked(packet any, includeHost bool) error {
	for _, player := range g.Players {
		err := g.netService.SendPacket(player.Connection, packet)
		if err != nil {
			return err
		}
	}

	if includeHost {
		err := g.netService.SendPacket(g.Host, packet)
		if err != nil {
			return err
		}
	}

	return nil
}

func (g *Game) OnPlayerJoin(name string, connection *websocket.Conn) {
	g.mu.Lock()
	defer g.mu.Unlock()

	fmt.Println(name, "joined the game")

	player := Player{
		Id:         uuid.New(),
		Name:       name,
		Connection: connection,
	}
	g.Players = append(g.Players, &player)

	g.netService.SendPacket(connection, ChangeGameStatePacket{
		State: g.State,
	})

	g.netService.SendPacket(g.Host, PlayerJoinPacket{
		Player: player,
	})
}

func (g *Game) OnPlayerDisconnect(player *Player) {
	g.mu.Lock()
	defer g.mu.Unlock()

	filter := []*Player{}
	for _, p := range g.Players {
		if p.Id == player.Id {
			continue
		}

		filter = append(filter, p)
	}

	fmt.Println(player.Name, "left the game")
	g.Players = filter
	g.netService.SendPacket(g.Host, PlayerDisconnectPacket{
		PlayerId: player.Id,
	})
}

func (g *Game) getAnsweredPlayers() []*Player {
	players := []*Player{}

	for _, player := range g.Players {
		if player.Answered {
			players = append(players, player)
		}
	}

	return players
}

func (g *Game) getCorrectAnsweredPlayers() []*Player {
	players := []*Player{}

	for _, player := range g.Players {
		if player.AnsweredCorrectly {
			players = append(players, player)
		}
	}

	return players
}

func (g *Game) getCurrentQuestion() entity.QuizQuestion {
	return g.Quiz.Questions[g.CurrentQuestion]
}

func (g *Game) isCorrectChoice(choiceIndex int) bool {
	choices := g.getCurrentQuestion().Choices
	if choiceIndex < 0 || choiceIndex >= len(choices) {
		return false
	}

	return choices[choiceIndex].Correct
}

func (g *Game) getPointsReward() int {
	answered := len(g.getCorrectAnsweredPlayers())
	orderReward := 1000 - (100 * math.Min(9, float64(answered)))
	timePenalty := 100 - int((math.Atan(float64(g.Time)/20))*80)

	return int(orderReward) - timePenalty
}

func (g *Game) OnPlayerAnswer(choice int, player *Player) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if g.State != PlayState || player.Answered {
		return
	}

	correct := g.isCorrectChoice(choice)
	if correct {
		player.LastAwardedPoints = g.getPointsReward()
		player.Points += player.LastAwardedPoints
	} else {
		player.LastAwardedPoints = 0
	}

	player.Answered = true
	player.AnsweredCorrectly = correct

	if len(g.getAnsweredPlayers()) == len(g.Players) {
		g.revealLocked()
	}
}
