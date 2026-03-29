package main

import (
	"context"
	"database/sql"
	"github.com/heroiclabs/nakama-common/runtime"
)


const (
    OpCodeMove   = 1 // When a player sends a move to the server
    OpCodeUpdate = 2 // When the server sends the board back to the players
)


type TicTacToeMatch struct{

}

type MatchState struct{
	Board []int
	Turn int
	Presences map[string]runtime.Presence `json:"-"`
	PlayerX string
	PlayerO string
	PlayerXName string
	PlayerOName string
	PlayerXUserID string
	PlayerOUserID string
	Winner int // 0: ongoing, 1: X, 2: O, 3: Draw
}

func InitModule(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, initializer runtime.Initializer) error {
    
    // 1. Create a Leaderboard to track comprehensive ranking!
    err := nk.LeaderboardCreate(ctx, "tic-tac-toe-stats", true, "desc", "set", "", map[string]interface{}{}, false)
    if err != nil {
        logger.Error("Failed to create leaderboard: %v", err)
        return err
    }

    // 2. Tell Nakama to register a new "Match" type named "tic-tac-toe"
    err = initializer.RegisterMatch("tic-tac-toe", func(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule) (runtime.Match, error) {
        // We will return our game logic object here soon
        return &TicTacToeMatch{}, nil
    })

    if err != nil {
        return err // If something went wrong during registration, tell the server
    }

    err = initializer.RegisterRpc("join_or_create_match", JoinOrCreateMatch)
    if err != nil {
        return err
    }

    err = initializer.RegisterRpc("debug_make_move", DebugMakeMove)
    if err != nil {
        return err
    }

    // 2. Log a message so we know it worked!
    logger.Info("Tic-Tac-Toe Module Loaded!")
    
    return nil // Return 'nil' to signal everything is perfect
}
