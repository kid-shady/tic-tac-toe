package main

import (
    "context"
    "database/sql"
    "github.com/heroiclabs/nakama-common/runtime"
)

func (m *TicTacToeMatch) MatchJoin(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, dispatcher runtime.MatchDispatcher, tick int64, state interface{}, presences []runtime.Presence) interface{} {
    s := state.(*MatchState)

    for _, p := range presences {
        // Add them to our "players registry"
        s.Presences[p.GetSessionId()] = p
        
        logger.Info("Player joined: %v", p.GetSessionId())
        // Fetch the up-to-date username from the Nakama module
        var currentUsername string
        users, err := nk.UsersGetId(ctx, []string{p.GetUserId()}, nil)
        if err == nil && len(users) > 0 {
            currentUsername = users[0].Username
        } else {
            currentUsername = p.GetUsername() // Fallback if lookup fails
        }

        if s.PlayerX == "" {
            s.PlayerX = p.GetSessionId()
            s.PlayerXName = currentUsername
            s.PlayerXUserID = p.GetUserId()
            logger.Info("Assigned %v (%v) as Player X", p.GetSessionId(), currentUsername)
        } else if s.PlayerO == "" {
            s.PlayerO = p.GetSessionId()
            s.PlayerOName = currentUsername
            s.PlayerOUserID = p.GetUserId()
            logger.Info("Assigned %v (%v) as Player O", p.GetSessionId(), currentUsername)
        }
    }

    // Broadcast the initial state so players see the board immediately!
    m.broadcastState(dispatcher, s)

    return s
}

