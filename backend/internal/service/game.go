package service

import (
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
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
	Connected         bool            `json:"-"`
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
	_ = g.netService.SendPacket(g.Host, packet)
	for _, player := range g.Players {
		if !player.Connected {
			continue
		}
		_ = g.netService.SendPacket(player.Connection, packet)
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

		if !player.Connected {
			continue
		}

		_ = g.netService.SendPacket(player.Connection, PlayerRevealPacket{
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
	g.Time = 15
	g.changeStateLocked(IntermissionState)

	packet := g.buildLeaderboardPacketLocked()
	_ = g.netService.SendPacket(g.Host, packet)
	for _, player := range g.Players {
		if !player.Connected {
			continue
		}
		_ = g.netService.SendPacket(player.Connection, packet)
	}
}

func (g *Game) buildLeaderboardPacketLocked() LeaderboardPacket {
	var questionName string
	if g.CurrentQuestion >= 0 && g.CurrentQuestion < len(g.Quiz.Questions) {
		currentQ := g.Quiz.Questions[g.CurrentQuestion]
		questionName = currentQ.Name
	}
	return LeaderboardPacket{
		Points:       g.getLeaderboard(),
		QuestionName: questionName,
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
		if !player.Connected {
			continue
		}
		if err := g.netService.SendPacket(player.Connection, packet); err != nil {
			fmt.Println(err)
		}
	}

	if includeHost {
		if err := g.netService.SendPacket(g.Host, packet); err != nil {
			return err
		}
	}

	return nil
}

func (g *Game) findPlayerByIdLocked(playerId string) *Player {
	if playerId == "" {
		return nil
	}
	for _, player := range g.Players {
		if player.Id.String() == playerId {
			return player
		}
	}
	return nil
}

func (g *Game) findPlayerByNameLocked(name string) *Player {
	normalized := strings.TrimSpace(name)
	if normalized == "" {
		return nil
	}
	for _, player := range g.Players {
		if strings.EqualFold(strings.TrimSpace(player.Name), normalized) {
			return player
		}
	}
	return nil
}

func (g *Game) syncPlayerStateLocked(player *Player) {
	if g.netService == nil {
		return
	}

	_ = g.netService.SendPacket(player.Connection, ChangeGameStatePacket{
		State: g.State,
	})
	_ = g.netService.SendPacket(player.Connection, PlayerSessionPacket{
		PlayerId:          player.Id.String(),
		TotalPoints:       player.Points,
		Answered:          player.Answered,
		LastAwardedPoints: player.LastAwardedPoints,
	})

	if g.State == IntermissionState {
		_ = g.netService.SendPacket(player.Connection, g.buildLeaderboardPacketLocked())
	} else if g.State == EndState {
		_ = g.netService.SendPacket(player.Connection, LeaderboardPacket{
			Points: g.getLeaderboard(),
		})
	}
}

func (g *Game) OnPlayerConnect(name string, playerId string, connection *websocket.Conn) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if existing := g.findPlayerByIdLocked(playerId); existing != nil {
		existing.Connection = connection
		existing.Connected = true
		fmt.Println(existing.Name, "reconnected to the game")
		g.syncPlayerStateLocked(existing)
		return
	}

	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" {
		if g.netService != nil {
			_ = g.netService.SendPacket(connection, JoinErrorPacket{
				Message: "Please enter a name to join the game.",
			})
		}
		return
	}

	if existingByName := g.findPlayerByNameLocked(trimmedName); existingByName != nil {
		if !existingByName.Connected {
			existingByName.Connection = connection
			existingByName.Connected = true
			fmt.Println(existingByName.Name, "reconnected by name")
			g.syncPlayerStateLocked(existingByName)
			return
		}

		if g.netService != nil {
			_ = g.netService.SendPacket(connection, JoinErrorPacket{
				Message: "That name is already taken in this game.",
			})
		}
		return
	}

	fmt.Println(trimmedName, "joined the game")

	player := Player{
		Id:         uuid.New(),
		Name:       trimmedName,
		Connection: connection,
		Connected:  true,
	}
	g.Players = append(g.Players, &player)

	g.syncPlayerStateLocked(&player)

	if g.netService != nil {
		_ = g.netService.SendPacket(g.Host, PlayerJoinPacket{
			Player: player,
		})
	}
}

func (g *Game) OnPlayerJoin(name string, connection *websocket.Conn) {
	g.OnPlayerConnect(name, "", connection)
}

func (g *Game) OnPlayerDisconnect(player *Player, connection *websocket.Conn) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if player == nil || (connection != nil && player.Connection != connection) {
		return
	}

	fmt.Println(player.Name, "disconnected from the game")
	player.Connected = false
	player.Connection = nil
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
	timePenalty := int(math.Sqrt(float64(60-g.Time)) * 12.9)

	return int(orderReward) - timePenalty
}

func (g *Game) allConnectedPlayersAnsweredLocked() bool {
	connectedCount := 0
	for _, player := range g.Players {
		if !player.Connected {
			continue
		}
		connectedCount++
		if !player.Answered {
			return false
		}
	}

	return connectedCount > 0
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

	if g.allConnectedPlayersAnsweredLocked() {
		g.revealLocked()
	}
}
