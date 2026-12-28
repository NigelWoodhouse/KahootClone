package service

import (
	"testing"

	"quiz.com/quiz/internal/entity"
)

func TestGetLeaderboardIncludesAllPlayers(t *testing.T) {
	game := Game{
		Players: []*Player{
			{Name: "Second", Points: 30},
			{Name: "Fourth", Points: 10},
			{Name: "First", Points: 40},
			{Name: "Third", Points: 20},
		},
	}

	leaderboard := game.getLeaderboard()
	want := []LeaderboardEntry{
		{Name: "First", Points: 40},
		{Name: "Second", Points: 30},
		{Name: "Third", Points: 20},
		{Name: "Fourth", Points: 10},
	}
	if len(leaderboard) != len(want) {
		t.Fatalf("got %d leaderboard entries, want %d", len(leaderboard), len(want))
	}

	for i, entry := range leaderboard {
		if entry != want[i] {
			t.Errorf("entry %d = {%q, %d}, want {%q, %d}", i, entry.Name, entry.Points, want[i].Name, want[i].Points)
		}
	}
}

func TestGetPointsRewardCountsOnlyCorrectAnswers(t *testing.T) {
	game := Game{
		Time: 0,
		Players: []*Player{
			{Answered: true, AnsweredCorrectly: true},
			{Answered: true, AnsweredCorrectly: false},
		},
	}

	if got, want := game.getPointsReward(), 800; got != want {
		t.Errorf("getPointsReward() = %d, want %d", got, want)
	}
}

func TestEndQuestionTransitionsPlayToReveal(t *testing.T) {
	game := Game{
		State:           PlayState,
		CurrentQuestion: 0,
		Time:            25,
		Quiz: entity.Quiz{
			Questions: []entity.QuizQuestion{
				{Name: "Question 1", Time: 30},
				{Name: "Question 2", Time: 30},
			},
		},
		Players: []*Player{
			{Name: "Answered", Points: 950, LastAwardedPoints: 950, Answered: true, AnsweredCorrectly: true},
			{Name: "Unanswered", Points: 200, LastAwardedPoints: 500, Answered: false},
		},
	}

	game.EndQuestion()

	if game.State != RevealState {
		t.Fatalf("game.State = %v, want %v", game.State, RevealState)
	}
	if game.Time != 5 {
		t.Errorf("game.Time = %d, want 5", game.Time)
	}
	if game.Players[1].LastAwardedPoints != 0 {
		t.Errorf("unanswered player LastAwardedPoints = %d, want 0", game.Players[1].LastAwardedPoints)
	}

	// Duplicate EndQuestion while in Reveal should not skip Reveal or advance to the next question.
	game.EndQuestion()
	if game.State != RevealState {
		t.Errorf("duplicate EndQuestion changed state to %v, want %v", game.State, RevealState)
	}
	if game.CurrentQuestion != 0 {
		t.Errorf("duplicate EndQuestion changed CurrentQuestion to %d, want 0", game.CurrentQuestion)
	}
}
