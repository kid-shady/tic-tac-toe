package main

import (
    "context"
    "database/sql"
    "encoding/json"
    "github.com/heroiclabs/nakama-common/runtime"
)

func (m *TicTacToeMatch) MatchSignal(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, data string) (interface{}, string) {
    s := state.(*MatchState)

    // 1. Unmarshal move data from signal
    var move struct {
        Index int `json:"index"`
    }
    if err := json.Unmarshal([]byte(data), &move); err != nil {
        return s, err.Error()
    }

    // 2. Validate and apply move
    if move.Index >= 0 && move.Index < 9 && s.Board[move.Index] == 0 && s.Winner == 0 {
        s.Board[move.Index] = s.Turn
        s.Winner = m.checkWinner(s.Board)

        // Switch the turn
        if s.Turn == 1 {
            s.Turn = 2
        } else {
            s.Turn = 1
        }

        // Broadcast current state
        m.broadcastState(dispatcher, s)
        logger.Info("SIGNAL MOVE: Board: %v | winner: %v", s.Board, s.Winner)
    }

    return s, ""
}
