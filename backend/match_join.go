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
		if s.PlayerX=="" {
			s.PlayerX = p.GetSessionId()
			s.PlayerXName = p.GetUsername()
			s.PlayerXUserID = p.GetUserId()
            logger.Info("Assigned %v as Player X", p.GetSessionId())
        } else if s.PlayerO == "" {
            s.PlayerO = p.GetSessionId()
			s.PlayerOName = p.GetUsername()
			s.PlayerOUserID = p.GetUserId()
            logger.Info("Assigned %v as Player O", p.GetSessionId())
		}
    }

    // Broadcast the initial state so players see the board immediately!
    m.broadcastState(dispatcher, s)

    return s
}
