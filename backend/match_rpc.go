package main

import (
    "context"
    "database/sql"
    "encoding/json"
    "github.com/heroiclabs/nakama-common/runtime"
)

// This RPC can be called from the Nakama Console to start a match
func JoinOrCreateMatch(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, payload string) (string, error) {
    var matchId string
    
    // 1. Look for an existing match with exactly 1 player
    limit := 1
    authoritative := true
    label := ""
    minSize := 1
    maxSize := 1 // Look for a match that needs 1 more player
    matches, err := nk.MatchList(ctx, limit, authoritative, label, &minSize, &maxSize, "")
    
    if err != nil {
        return "", err
    }

    if len(matches) > 0 {
        // 2. Found an open match! Join it.
        matchId = matches[0].GetMatchId()
    } else {
        // 3. No open matches found, create a new one.
        matchId, err = nk.MatchCreate(ctx, "tic-tac-toe", nil)
        if err != nil {
            return "", err
        }
    }

    // Return the match_id to the frontend
    response := map[string]string{"match_id": matchId}
    responseBytes, _ := json.Marshal(response)
    return string(responseBytes), nil
}


// DebugMakeMove lets us simulate a move from the console
func DebugMakeMove(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, payload string) (string, error) {
    var input struct {
        MatchId string `json:"match_id"`
        Index   int    `json:"index"`
    }
    if err := json.Unmarshal([]byte(payload), &input); err != nil {
        return "", err
    }

    // Wrap it in a JSON for Signal
    movePayload := map[string]int{"index": input.Index}
    moveJson, _ := json.Marshal(movePayload)

    // Forward to the match!
    _, err := nk.MatchSignal(ctx, input.MatchId, string(moveJson))
    if err != nil {
        return "", err
    }

    // Return a JSON object for the Console
    res := map[string]string{"status": "Move sent!"}
    resBytes, _ := json.Marshal(res)
    return string(resBytes), nil
}
