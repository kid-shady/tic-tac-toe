 package main

import (
    "context"
    "database/sql"
    "github.com/heroiclabs/nakama-common/runtime"
)

func (m *TicTacToeMatch) MatchInit(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, params map[string]interface{}) (interface{}, int, string) {
    // 1. Create a "fresh" state
    state := &MatchState{
        Board: make([]int, 9), // 9 empty squares
        Turn:  1,              // X starts 
        Presences: make(map[string]runtime.Presence),
    }
    
    // 2. Return (State, TickRate, Label)
    // TickRate = 1 (run the loop once per second)
    // Label = "" (optional description)
    return state, 1, ""
}
