package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/JStanislav/quoridor-clone/config"
	"github.com/JStanislav/quoridor-clone/external"
	"github.com/JStanislav/quoridor-clone/gamemanager"
	middleware "github.com/JStanislav/quoridor-clone/middlewares"
	ws "github.com/JStanislav/quoridor-clone/websocket"
)

func main() {
	config := config.LoadConfig()

	slog.Info("Server is running", "port", config.Port)

	mux := http.NewServeMux()

	gamesContainer := gamemanager.NewGamesContainer(1)
	updateStatsServiceClient := external.NewUpdateStatsServiceHTTPClient("") // a NATS client can be used too, just for fun.

	handlerContext := context.WithValue(context.Background(), "TimeoutAfterGameOver", time.Duration(config.TimeoutAfterGameOver)*time.Second)
	handlerContext = context.WithValue(handlerContext, "ReconnectionGracePeriod", time.Duration(config.ReconnectionGracePeriod)*time.Second)

	games := gamemanager.Games(gamesContainer.Games)
	wsHandler := ws.NewHandler(handlerContext, &games, updateStatsServiceClient)

	mux.HandleFunc("/play/{game_id}", wsHandler.StartOrJoinGame)
	mux.HandleFunc("/ping/{hash}", wsHandler.GamePing)
	mux.HandleFunc("/game_stats", wsHandler.GamesList)

	mux.HandleFunc("/health", wsHandler.HealthCheck)

	configMiddleware := middleware.NewCORSConfig(config.Cors.AllowedOrigins, config.Cors.AllowedMethods)
	handler := middleware.CORS(configMiddleware)(mux)
	handler = middleware.LogRequest(handler)

	err := http.ListenAndServe(fmt.Sprintf(":%s", config.Port), handler)
	if err != nil {
		slog.Error("closing server", "error", err)
	}
}
