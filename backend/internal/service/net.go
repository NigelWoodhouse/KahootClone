package service

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/gofiber/contrib/websocket"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"quiz.com/quiz/internal/entity"
)

type NetService struct {
	quizService *QuizService

	games []*Game
}

func Net(quizService *QuizService) *NetService {
	return &NetService{
		quizService: quizService,
		games:       []*Game{},
	}
}

type ConnectPacket struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	PlayerId string `json:"playerId,omitempty"`
}

type HostGamePacket struct {
	QuizId string `json:"quizId"`
}

type QuestionShowPacket struct {
	Question entity.QuizQuestion `json:"question"`
}

type ChangeGameStatePacket struct {
	State GameState `json:"state"`
}

type PlayerJoinPacket struct {
	Player Player `json:"player"`
}

type PlayerDisconnectPacket struct {
	PlayerId uuid.UUID `json:"playerId"`
}

type CancelGamePacket struct {
}

type StartGamePacket struct {
}

type EndQuestionPacket struct {
}

type PlayerSessionPacket struct {
	PlayerId          string `json:"playerId"`
	TotalPoints       int    `json:"totalPoints"`
	Answered          bool   `json:"answered"`
	LastAwardedPoints int    `json:"lastAwardedPoints"`
}

type JoinErrorPacket struct {
	Message string `json:"message"`
}

type TickPacket struct {
	Tick int `json:"tick"`
}

type QuestionAnswerPacket struct {
	Question int `json:"question"`
}

type PlayerRevealPacket struct {
	Points int `json:"points"`
}

type LeaderboardPacket struct {
	Points       []LeaderboardEntry `json:"points"`
	Image        string             `json:"image,omitempty"`
	QuestionName string             `json:"questionName,omitempty"`
}

func (c *NetService) packetIdToPacket(packetId uint8) any {
	switch packetId {
	case 0:
		{
			return &ConnectPacket{}
		}
	case 1:
		{
			return &HostGamePacket{}
		}
	case 5:
		{
			return &StartGamePacket{}
		}
	case 7:
		{
			return &QuestionAnswerPacket{}
		}
	case 11:
		{
			return &CancelGamePacket{}
		}
	case 12:
		{
			return &EndQuestionPacket{}
		}
	case 13:
		{
			return &PlayerSessionPacket{}
		}
	case 14:
		{
			return &JoinErrorPacket{}
		}
	}

	return nil
}

func (c *NetService) packetToPacketId(packet any) (uint8, error) {
	switch packet.(type) {
	case HostGamePacket:
		{
			return 1, nil
		}
	case QuestionShowPacket:
		{
			return 2, nil
		}
	case ChangeGameStatePacket:
		{
			return 3, nil
		}
	case PlayerJoinPacket:
		{
			return 4, nil
		}
	case TickPacket:
		{
			return 6, nil
		}
	case PlayerRevealPacket:
		{
			return 8, nil
		}
	case LeaderboardPacket:
		{
			return 9, nil
		}
	case PlayerDisconnectPacket:
		{
			return 10, nil
		}
	case CancelGamePacket:
		{
			return 11, nil
		}
	case EndQuestionPacket:
		{
			return 12, nil
		}
	case PlayerSessionPacket:
		{
			return 13, nil
		}
	case JoinErrorPacket:
		{
			return 14, nil
		}
	}

	return 0, errors.New("invalid packet type")
}

func (c *NetService) getGameByCode(code string) *Game {
	for _, game := range c.games {
		if game.Code == code {
			return game
		}
	}

	return nil
}

func (c *NetService) getGameByHost(host *websocket.Conn) *Game {
	for _, game := range c.games {
		if game.Host == host {
			return game
		}
	}

	return nil
}

func (c *NetService) getGameByPlayer(con *websocket.Conn) (*Game, *Player) {
	for _, game := range c.games {
		for _, player := range game.Players {
			if player.Connection == con {
				return game, player
			}
		}
	}

	return nil, nil
}

func (c *NetService) OnDisconnect(con *websocket.Conn) {
	game, player := c.getGameByPlayer(con)
	if game == nil {
		return
	}

	game.OnPlayerDisconnect(player, con)
}

func (c *NetService) OnIncomingMessage(con *websocket.Conn, mt int, msg []byte) {
	if len(msg) < 2 {
		return
	}

	packetId := msg[0]
	data := msg[1:]

	packet := c.packetIdToPacket(packetId)
	if packet == nil {
		return
	}

	err := json.Unmarshal(data, packet)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(packet)

	switch data := packet.(type) {
	case *ConnectPacket:
		{
			game := c.getGameByCode(data.Code)
			if game == nil {
				_ = c.SendPacket(con, CancelGamePacket{})
				return
			}

			game.OnPlayerConnect(data.Name, data.PlayerId, con)
			break
		}
	case *HostGamePacket:
		{
			quizId, err := primitive.ObjectIDFromHex(data.QuizId)
			if err != nil {
				fmt.Println(err)
				return
			}

			quiz, err := c.quizService.quizCollection.GetQuizById(quizId)
			if err != nil {
				fmt.Println(err)
				return
			}

			if quiz == nil {
				return
			}

			game := newGame(*quiz, con, c)
			c.games = append(c.games, &game)

			c.SendPacket(con, HostGamePacket{
				QuizId: game.Code,
			})
			c.SendPacket(con, ChangeGameStatePacket{
				State: game.State,
			})
			break
		}
	case *StartGamePacket:
		{
			game := c.getGameByHost(con)
			if game == nil {
				return
			}

			game.StartOrSkip()
			break
		}
	case *EndQuestionPacket:
		{
			game := c.getGameByHost(con)
			if game == nil {
				return
			}

			game.EndQuestion()
			break
		}
	case *CancelGamePacket:
		{
			game := c.getGameByHost(con)
			if game == nil {
				return
			}

			game.Ended = true
			for i, activeGame := range c.games {
				if activeGame == game {
					copy(c.games[i:], c.games[i+1:])
					c.games[len(c.games)-1] = nil
					c.games = c.games[:len(c.games)-1]
					break
				}
			}

			for _, player := range game.Players {
				if !player.Connected {
					continue
				}
				if err := c.SendPacket(player.Connection, CancelGamePacket{}); err != nil {
					fmt.Println(err)
				}
			}
			if err := c.SendPacket(con, CancelGamePacket{}); err != nil {
				fmt.Println(err)
			}
			break
		}
	case *QuestionAnswerPacket:
		{
			game, player := c.getGameByPlayer(con)
			if game == nil {
				return
			}

			game.OnPlayerAnswer(data.Question, player)
			break
		}
	}
}

func (c *NetService) SendPacket(connection *websocket.Conn, packet any) error {
	if connection == nil {
		return nil
	}

	bytes, err := c.PacketToBytes(packet)
	if err != nil {
		return err
	}

	return connection.WriteMessage(websocket.BinaryMessage, bytes)
}

func (c *NetService) PacketToBytes(packet any) ([]byte, error) {
	packetId, err := c.packetToPacketId(packet)
	if err != nil {
		return nil, err
	}

	bytes, err := json.Marshal(packet)
	if err != nil {
		return nil, err
	}

	final := append([]byte{packetId}, bytes...)
	return final, nil
}
